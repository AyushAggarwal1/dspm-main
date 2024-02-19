package k8score

import (
	"archive/tar"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/clouddefenseai/dbscanner/pkg/k8s"
	log "github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	corev1client "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/remotecommand"
)

func waitForPodRunning(clientset *kubernetes.Clientset, namespaceName, podName string) error {
	log.Info("Creating pod ", podName, " in the namespace ", namespaceName)
	timeout := 5 * time.Minute // You can adjust the timeout duration as needed
	deadline := time.Now().Add(timeout)

	for {
		pod, err := clientset.CoreV1().Pods(namespaceName).Get(context.Background(), podName, metav1.GetOptions{})
		if err != nil {
			return err
		}

		if pod.Status.Phase == "Running" {
			return nil
		}

		if time.Now().After(deadline) {
			return fmt.Errorf("timed out waiting for pod to reach the Running phase")
		}

		// Wait for a short duration before checking again
		time.Sleep(5 * time.Second)
	}
}

func CreatePostgreSqlPod(config *rest.Config, imageName string) error {
	clientset, err := kubernetes.NewForConfig(config)
	namespaceName := "default"
	podName := "postgres-debug-pod"
	if err != nil {
		return err
	}

	// Define the pod spec
	pod := &v1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      podName,
			Namespace: namespaceName,
		},
		Spec: v1.PodSpec{
			Containers: []v1.Container{
				{
					Name:  "postgres-debug-container",
					Image: imageName,
					Env: []v1.EnvVar{
						{
							Name:  "POSTGRES_PASSWORD",
							Value: "cd-debug-pass",
						},
					},
				},
			},
		},
	}

	_, err = clientset.CoreV1().Pods(namespaceName).Create(context.Background(), pod, metav1.CreateOptions{})
	if err != nil {
		return err
	}

	waitForPodRunning(clientset, namespaceName, podName)
	log.Info("Started pod ", podName, " in the namespace ", namespaceName)
	return nil
}

type pod struct {
	Name          string
	Namespace     string
	ContainerName string
}

func InitRestClient() (*rest.Config, error, *corev1client.CoreV1Client) {
    // Instantiate loader for kubeconfig file.
    kubeconfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
        clientcmd.NewDefaultClientConfigLoadingRules(),
        &clientcmd.ConfigOverrides{},
    )
    // Get a rest.Config from the kubeconfig file.  This will be passed into all
    // the client objects we create.
    restconfig, err := kubeconfig.ClientConfig()
    if err != nil {
        panic(err)
    }
    // Create a Kubernetes core/v1 client.
    coreclient, err := corev1client.NewForConfig(restconfig)
    if err != nil {
        panic(err)
    }
    return restconfig, err, coreclient
}

type fileSpec struct {
	PodName      string
	PodNamespace string
	File         pathSpec
}

type pathSpec interface {
	String() string
}

// localPath represents a client-native path, which will differ based
// on the client OS, its methods will use path/filepath package which
// is OS dependant
type localPath struct {
	file string
}

func newLocalPath(fileName string) localPath {
	file := stripTrailingSlash(fileName)
	return localPath{file: file}
}

func (p localPath) String() string {
	return p.file
}

func (p localPath) Dir() localPath {
	return newLocalPath(filepath.Dir(p.file))
}

func (p localPath) Base() localPath {
	return newLocalPath(filepath.Base(p.file))
}

func (p localPath) Clean() localPath {
	return newLocalPath(filepath.Clean(p.file))
}

func (p localPath) Join(elem pathSpec) localPath {
	return newLocalPath(filepath.Join(p.file, elem.String()))
}

func (p localPath) Glob() (matches []string, err error) {
	return filepath.Glob(p.file)
}

func (p localPath) StripSlashes() localPath {
	return newLocalPath(stripLeadingSlash(p.file))
}

func isRelative(base, target localPath) bool {
	relative, err := filepath.Rel(base.String(), target.String())
	if err != nil {
		return false
	}
	return relative == "." || relative == stripPathShortcuts(relative)
}

// remotePath represents always UNIX path, its methods will use path
// package which is always using `/`
type remotePath struct {
	file string
}

func newRemotePath(fileName string) remotePath {
	// we assume remote file is a linux container but we need to convert
	// windows path separators to unix style for consistent processing
	file := strings.ReplaceAll(stripTrailingSlash(fileName), `\`, "/")
	return remotePath{file: file}
}

func (p remotePath) String() string {
	return p.file
}

func (p remotePath) Dir() remotePath {
	return newRemotePath(path.Dir(p.file))
}

func (p remotePath) Base() remotePath {
	return newRemotePath(path.Base(p.file))
}

func (p remotePath) Clean() remotePath {
	return newRemotePath(path.Clean(p.file))
}

func (p remotePath) Join(elem pathSpec) remotePath {
	return newRemotePath(path.Join(p.file, elem.String()))
}

func (p remotePath) StripShortcuts() remotePath {
	p = p.Clean()
	return newRemotePath(stripPathShortcuts(p.file))
}

func (p remotePath) StripSlashes() remotePath {
	return newRemotePath(stripLeadingSlash(p.file))
}

// strips trailing slash (if any) both unix and windows style
func stripTrailingSlash(file string) string {
	if len(file) == 0 {
		return file
	}
	if file != "/" && strings.HasSuffix(string(file[len(file)-1]), "/") {
		return file[:len(file)-1]
	}
	return file
}

func stripLeadingSlash(file string) string {
	// tar strips the leading '/' and '\' if it's there, so we will too
	return strings.TrimLeft(file, `/\`)
}

// stripPathShortcuts removes any leading or trailing "../" from a given path
func stripPathShortcuts(p string) string {
	newPath := p
	trimmed := strings.TrimPrefix(newPath, "../")

	for trimmed != newPath {
		newPath = trimmed
		trimmed = strings.TrimPrefix(newPath, "../")
	}

	// trim leftover {".", ".."}
	if newPath == "." || newPath == ".." {
		newPath = ""
	}

	if len(newPath) > 0 && string(newPath[0]) == "/" {
		return newPath[1:]
	}

	return newPath
}

func makeTar(src localPath, dest remotePath, writer io.Writer) error {
	// TODO: use compression here?
	tarWriter := tar.NewWriter(writer)
	defer tarWriter.Close()

	srcPath := src.Clean()
	destPath := dest.Clean()
	return recursiveTar(srcPath.Dir(), srcPath.Base(), destPath.Dir(), destPath.Base(), tarWriter)
}

func recursiveTar(srcDir, srcFile localPath, destDir, destFile remotePath, tw *tar.Writer) error {
	matchedPaths, err := srcDir.Join(srcFile).Glob()
	if err != nil {
		return err
	}
	for _, fpath := range matchedPaths {
		stat, err := os.Lstat(fpath)
		if err != nil {
			return err
		}
		if stat.IsDir() {
			files, err := os.ReadDir(fpath)
			if err != nil {
				return err
			}
			if len(files) == 0 {
				//case empty directory
				hdr, _ := tar.FileInfoHeader(stat, fpath)
				hdr.Name = destFile.String()
				if err := tw.WriteHeader(hdr); err != nil {
					return err
				}
			}
			for _, f := range files {
				if err := recursiveTar(srcDir, srcFile.Join(newLocalPath(f.Name())),
					destDir, destFile.Join(newRemotePath(f.Name())), tw); err != nil {
					return err
				}
			}
			return nil
		} else if stat.Mode()&os.ModeSymlink != 0 {
			//case soft link
			hdr, _ := tar.FileInfoHeader(stat, fpath)
			target, err := os.Readlink(fpath)
			if err != nil {
				return err
			}

			hdr.Linkname = target
			hdr.Name = destFile.String()
			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}
		} else {
			//case regular file or other file type like pipe
			hdr, err := tar.FileInfoHeader(stat, fpath)
			if err != nil {
				return err
			}
			hdr.Name = destFile.String()

			if err := tw.WriteHeader(hdr); err != nil {
				return err
			}

			f, err := os.Open(fpath)
			if err != nil {
				return err
			}
			defer f.Close()

			if _, err := io.Copy(tw, f); err != nil {
				return err
			}
			return f.Close()
		}
	}
	return nil
}

func (i *pod) copyToPod(srcPath string, destPath string) error {
    restconfig, err, coreclient := InitRestClient()

    reader, writer := io.Pipe()
    if destPath != "/" && strings.HasSuffix(string(destPath[len(destPath)-1]), "/") {
        destPath = destPath[:len(destPath)-1]
    }
    if err := checkDestinationIsDir(i, destPath); err == nil {
        destPath = destPath + "/" + path.Base(srcPath)
    }
    go func() {
        defer writer.Close()
        _ = makeTar(newLocalPath(srcPath), newRemotePath(destPath), writer)
    }()
    var cmdArr []string

    cmdArr = []string{"tar", "-xf", "-"}
    destDir := path.Dir(destPath)
    if len(destDir) > 0 {
        cmdArr = append(cmdArr, "-C", destDir)
    }
    //remote shell.
    req := coreclient.RESTClient().
        Post().
        Namespace(i.Namespace).
        Resource("pods").
        Name(i.Name).
        SubResource("exec").
        VersionedParams(&v1.PodExecOptions{
            Container: i.ContainerName,
            Command:   cmdArr,
            Stdin:     true,
            Stdout:    true,
            Stderr:    true,
            TTY:       false,
        }, scheme.ParameterCodec)

    exec, err := remotecommand.NewSPDYExecutor(restconfig, "POST", req.URL())
    if err != nil {
        log.Fatalf("error %s\n", err)
        return err
    }
    err = exec.StreamWithContext(context.Background(),remotecommand.StreamOptions{
        Stdin:  reader,
        Stdout: os.Stdout,
        Stderr: os.Stderr,
        Tty:    false,
    })
    if err != nil {
        log.Fatalf("error %s\n", err)
        return err
    }
    return nil
}

func (i *pod) Exec(cmd []string) error {
	kubeconfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{},
	)

	restconfig, err := kubeconfig.ClientConfig()
	if err != nil {
		panic(err)
	}

	coreclient, err := corev1client.NewForConfig(restconfig)
	if err != nil {
		panic(err)
	}

	req := coreclient.RESTClient().
		Post().
		Namespace(i.Namespace).
		Resource("pods").
		Name(i.Name).
		SubResource("exec").
		VersionedParams(&v1.PodExecOptions{
			Container: i.ContainerName,
			Command:   cmd,
			Stdin:     true,
			Stdout:    true,
			Stderr:    true,
			TTY:       false,
		}, scheme.ParameterCodec)

	exec, err := remotecommand.NewSPDYExecutor(restconfig, "POST", req.URL())
	if err != nil {
		log.Fatalf("error %s\n", err)
		return err
	}
	err = exec.StreamWithContext(context.Background(),remotecommand.StreamOptions{
		Stdin:  strings.NewReader(""),
		Stdout: os.Stdout,
		Stderr: os.Stderr,
		Tty:    false,
	})
	if err != nil {
		return err
	}
	return nil
}
func checkDestinationIsDir(i *pod, destPath string) error {
    return i.Exec([]string{"test", "-d", destPath})
}

func untarAll(reader io.Reader, destDir, prefix string) error {
    tarReader := tar.NewReader(reader)
    for {
        header, err := tarReader.Next()
        if err != nil {
            if err != io.EOF {
                return err
            }
            break
        }

        if !strings.HasPrefix(header.Name, prefix) {
            return fmt.Errorf("tar contents corrupted")
        }

        mode := header.FileInfo().Mode()
        destFileName := filepath.Join(destDir, header.Name[len(prefix):])

        baseName := filepath.Dir(destFileName)
        if err := os.MkdirAll(baseName, 0755); err != nil {
            return err
        }
        if header.FileInfo().IsDir() {
            if err := os.MkdirAll(destFileName, 0755); err != nil {
                return err
            }
            continue
        }

        evaledPath, err := filepath.EvalSymlinks(baseName)
        if err != nil {
            return err
        }

        if mode&os.ModeSymlink != 0 {
            linkname := header.Linkname

            if !filepath.IsAbs(linkname) {
                _ = filepath.Join(evaledPath, linkname)
            }

            if err := os.Symlink(linkname, destFileName); err != nil {
                return err
            }
        } else {
            outFile, err := os.Create(destFileName)
            if err != nil {
                return err
            }
            defer outFile.Close()
            if _, err := io.Copy(outFile, tarReader); err != nil {
                return err
            }
            if err := outFile.Close(); err != nil {
                return err
            }
        }
    }

    return nil
}

func getPrefix(file string) string {
    return strings.TrimLeft(file, "/")
}

type InnerPodCommandMetadata struct{
	ContainerName string;
	PodName string;
	Namespace string;
	Client *kubernetes.Clientset;
	Command []string;
	Config* rest.Config
}

func (metadata *InnerPodCommandMetadata)RunCommandWithinPod()error{
	client := metadata.Client
	req := client.CoreV1().RESTClient().Post().Resource("pods").Name(metadata.PodName).Namespace(metadata.Namespace).SubResource("exec").VersionedParams(
		&v1.PodExecOptions{
			Container: metadata.ContainerName,
			Command:   metadata.Command,
			Stdin:     false,
			Stdout:    true,
			Stderr:    true,
			TTY:       false,
		}, scheme.ParameterCodec,
	)
	executor, err := remotecommand.NewSPDYExecutor(metadata.Config, "POST", req.URL())
	if err != nil{
		return err
	}

	err = executor.StreamWithContext(context.Background(), remotecommand.StreamOptions{
		Stderr: os.Stderr,
		Stdout: os.Stdout,
	})
	if err != nil {
		return err
	}
	return nil
}


func CreateMysqlDebugPod(config *rest.Config, imageName string) error {

	clientset, err := kubernetes.NewForConfig(config)
	namespaceName := "default"
	podName := "mysql-debug-pod"
	if err != nil {
	    return err
	}

	// Define the pod spec
	newPod := &v1.Pod{
	    ObjectMeta: metav1.ObjectMeta{
	        Name:   podName   ,
	        Namespace: namespaceName,
	    },
	    Spec: v1.PodSpec{
	        Containers: []v1.Container{
	            {
	                Name:  "mysql-debug-container",
	                Image: imageName,
	                Env: []v1.EnvVar{
	                    {
	                        Name:  "MYSQL_ROOT_PASSWORD",
	                        Value: "cd-debug-pass",
	                    },
	                },

	            },
	        },

	    },

	}

	_, err = clientset.CoreV1().Pods(namespaceName).Create(context.Background(), newPod, metav1.CreateOptions{})
	if err != nil {
	    return err
	}

	waitForPodRunning(clientset,namespaceName,podName)
	log.Info("Started pod ",podName," in the namespace ",namespaceName)

	currentPod := pod{
		Name:"mysql-debug-pod",
		Namespace:"default",
		ContainerName:"mysql-debug-container",
	}
	err = currentPod.copyToPod("/tmp/mysql.dump","/tmp/backup.sql")
	if err != nil{
		return err
	}
	log.Info("Successfully copied the file to the pod at /tmp/backup.sql")

	// command := []string{"mysqldump", "--password=" + "cd-debug-pass", "<","/tmp/backup.sql"}
	
	// podCommandMetadata := InnerPodCommandMetadata{
	// 	ContainerName:"mysql-debug-container",
	// 	PodName:"mysql-debug-pod",
	// 	Namespace:"default",
	// 	Client:clientset,
	// 	Config:config,
	// 	Command:command,
	// }
	service := &v1.Service{
        ObjectMeta: metav1.ObjectMeta{
            Name: "mysql-debug-service",
        },
        Spec: v1.ServiceSpec{
            Selector: map[string]string{
                "app": "mysql-debug-pod",
            },
            Ports: []v1.ServicePort{
                {
                    Protocol:   v1.ProtocolTCP,
                    Port:       3306,
                    TargetPort: intstr.FromInt(3306),
					NodePort: 32000,
                },
            },
            Type: v1.ServiceTypeNodePort, 
        },
    }

	_, err = clientset.CoreV1().Services("default").Create(context.Background(), service, metav1.CreateOptions{})
	if err != nil{
		return err
	}
	log.Info("Created service for exposing mysql-debug-pod")
	// err = podCommandMetadata.RunCommandWithinPod()
	// if err != nil{
	// 	log.Error("Command executor: ",err)
	// }

	return nil
}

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
	// _, err := k8s.CreateClient(kubeconfigPath)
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
						err = CreateMysqlDebugPod(config, container.Image)
						if err != nil {
							log.Error("Error creating pods: ", err)
						}
					} else if envVar.Name == "POSTGRES_PASSWORD" {
						// Create postgresql pod
						err = CreatePostgreSqlPod(config, container.Image)
						if err != nil {
							log.Error("Error creating pods: ", err)
						}
					}

				}
			}
		}
	}
	return nil
}
