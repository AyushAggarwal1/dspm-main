package k8score

import (
	"context"
	"os"

	"github.com/clouddefenseai/dbscanner/pkg/k8s"
	v1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
)

type ScanParams struct {
	ContainerName  string
	ImageName      string
	PodName        string
	Namespace      string
	KubeconfigPath string
	EnvVars        map[string]string
}

func (params *ScanParams) StartMongodbScan() error {
	username := params.EnvVars["MONGO_INITDB_ROOT_USERNAME"]
	password := params.EnvVars["MONGO_INITDB_ROOT_PASSWORD"]
	client, err := k8s.CreateClient(params.KubeconfigPath)
	var command []string
	if err != nil {
		return err
	}
	config, err := clientcmd.BuildConfigFromFlags("", params.KubeconfigPath)
	if err != nil {
		return err
	}
	if len(username) == 0 || len(password) == 0 {
		// No authentication, create backup without using any creds
		command = []string{"mongodump","--out=/tmp/mongodump"}
	} else {
		command = []string{"mongodump","--username",username,"--password",password,"--out=/tmp/mongodump"}
	}
	pods, err := k8s.GetPods(client, params.Namespace)
	if err != nil {
		return err
	}
	for _, pod := range pods.Items {
		if pod.Name == params.PodName {
			req := client.CoreV1().RESTClient().Post().Resource("pods").Name(params.PodName).Namespace(params.Namespace).SubResource("exec").VersionedParams(
				&v1.PodExecOptions{
					Container: params.ContainerName,
					Command:   command,
					Stdin:     false,
					Stdout:    false,
					Stderr:    true,
					TTY:       false,
				}, scheme.ParameterCodec,
			)
			executor, err := remotecommand.NewSPDYExecutor(config, "POST", req.URL())
			if err != nil {
				return err
			}
			if err = executor.StreamWithContext(context.Background(), remotecommand.StreamOptions{
				Stderr: os.Stderr,
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (params* ScanParams)CreateMongoDbTargetPod() {
	
}
