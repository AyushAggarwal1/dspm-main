package k8score

import (
	"context"
	"os"
	"strings"

	"github.com/clouddefenseai/dbscanner/pkg/k8s"
	log "github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
)

func GetDatabases(kubeconfigPath string) (map[string]bool, error) {
	client, err := k8s.CreateClient(kubeconfigPath)
	// var pd* v1.Pod
	if err != nil {
		return nil, err
	}
	namespaces, err := k8s.GetNamespaces(client)
	if err != nil {
		return nil, err
	}
	databases := make(map[string]bool)
	for _, namespace := range namespaces {
		pods, err := k8s.GetPods(client, namespace)
		if err != nil {
			log.Error(err)
		} else {
			for _, pod := range pods.Items {
				containers := pod.Spec.Containers
				for _, container := range containers {
					imageName := container.Image
					if strings.Contains(imageName, "mysql") {
						databases["mysql"] = true
					} else if strings.Contains(imageName, "postgres") {
						databases["postgres"] = true
					} else if strings.Contains(imageName, "mongo") {
						databases["mongo"] = true
					}
				}
			}
		}
	}
	return databases, nil
}

func StartKubernetesScan(kubeconfigPath string) error {
	log.Info("Starting kubernetes scan..")
	client, err := k8s.CreateClient(kubeconfigPath)
	if err != nil {
		return err
	}
	config, err := clientcmd.BuildConfigFromFlags("", kubeconfigPath)
	if err != nil {
		return err
	}
	namespaces, err := k8s.GetNamespaces(client)
	if err != nil {
		return err
	}
	for _, namespace := range namespaces {
		pods, err := k8s.GetPods(client, namespace)
		if err != nil {
			log.Error(err)
			continue
		}
		for _, pod := range pods.Items {
			for _, container := range pod.Spec.Containers {
				envVars := container.Env
				for _, envVar := range envVars {
					if envVar.Name == "MYSQL_ROOT_PASSWORD" {
						mysqlPassword := envVar.Value
						command := []string{"mysqldump", "--password=" + mysqlPassword, "--all-databases"}
						req := client.CoreV1().RESTClient().Post().Resource("pods").Name(pod.Name).Namespace(namespace).SubResource("exec").VersionedParams(
							&v1.PodExecOptions{
								Container: container.Name,
								Command:   command,
								Stdin:     false,
								Stdout:    true,
								Stderr:    true,
								TTY:       false,
							}, scheme.ParameterCodec,
						)
						executor, err := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
						if err != nil {
							log.Error(err)
						}
						dbDump, err := os.Create("/tmp/mysql.dump")
						if err != nil {
							log.Error(err)
						}
						err = executor.StreamWithContext(context.Background(), remotecommand.StreamOptions{
							Stderr: os.Stderr,
							Stdout: dbDump,
						})
						if err != nil {
							log.Error(err)
						}
					}
				}
			}
		}
	}
	return nil
}
