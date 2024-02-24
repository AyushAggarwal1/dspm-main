package k8score

import (
	"context"
	"time"

	"github.com/clouddefenseai/dbscanner/core/database"
	log "github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

func CreatePostgreSqlDebugPod(config *rest.Config, imageName string) error {
	log.Info("Creating postgres debug pod")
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
	currentPod := UserPod{
		Name:          "postgres-debug-pod",
		Namespace:     "default",
		ContainerName: "postgres-debug-container",
	}
	err = currentPod.CopyToPod("/tmp/postgres.dump", "/tmp/backup.sql")
	if err != nil {
		return err
	}
	log.Info("Successfully copied the file to the pod at /tmp/backup.sql")

	service := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name: "postgres-debug-service",
		},
		Spec: v1.ServiceSpec{
			Selector: map[string]string{
				"app": "postgres-debug-pod",
			},
			Ports: []v1.ServicePort{
				{
					Protocol:   v1.ProtocolTCP,
					Port:       5432,
					TargetPort: intstr.FromInt(5432),
					NodePort:   32001,
				},
			},
			Type: v1.ServiceTypeLoadBalancer,
		},
	}

	_, err = clientset.CoreV1().Services("default").Create(context.Background(), service, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	log.Info("Created service for exposing postgres-debug-pod")

	var cmdMetadata InnerPodCommandMetadata
	cmdMetadata.Client = clientset
	cmdMetadata.Command = []string{"psql", "-U","postgres","-f","/tmp/backup.sql"}
	cmdMetadata.ContainerName = "postgres-debug-container"
	cmdMetadata.Config = config
	cmdMetadata.PodName = "postgres-debug-pod"
	cmdMetadata.Namespace = "default"

	log.Info("Copying important scripts to the pod")
	err = currentPod.CopyToPod("/home/sh4dy/postgres-script.sh", "/tmp/postgres-script.sh")
	if err != nil {
		return err
	}
	err = currentPod.CopyToPod("/home/sh4dy/dev-stuff/cool-stuff/dbscan/config/rules.toml", "/tmp/rules.toml")
	if err != nil {
		return err
	}
	err = currentPod.CopyToPod("/home/sh4dy/dev-stuff/cool-stuff/dbscan/config/scanner.toml", "/tmp/scanner.toml")
	if err != nil {
		return err
	}
	log.Info("Waiting for postgres daemon to start..")
	time.Sleep(10 * time.Second)
	err = cmdMetadata.RunCommandWithinPod()
	if err != nil {
		return err
	}
	log.Info("Successfully loaded the backup into the database")
	log.Info("Listing databases")
	var creds database.DbCreds
	creds.Username = "postgres"
	creds.Password = "cd-debug-pass"
	creds.Ip = service.Spec.ExternalIPs[0]
	creds.Port = 5432
	creds.Dbname = ""

	dbs := database.PostgresListDatabases(&creds)
	for _,db := range dbs{
		log.Info(db)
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
			Name:      podName,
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
						{
							Name:  "DBSCANNER_CONFIGDIR",
							Value: "/tmp",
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

	waitForPodRunning(clientset, namespaceName, podName)
	log.Info("Started pod ", podName, " in the namespace ", namespaceName)

	currentPod := UserPod{
		Name:          "mysql-debug-pod",
		Namespace:     "default",
		ContainerName: "mysql-debug-container",
	}
	err = currentPod.CopyToPod("/tmp/mysql.dump", "/tmp/backup.sql")
	if err != nil {
		return err
	}
	log.Info("Successfully copied the file to the pod at /tmp/backup.sql")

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
					NodePort:   32000,
				},
			},
			Type: v1.ServiceTypeLoadBalancer,
		},
	}

	_, err = clientset.CoreV1().Services("default").Create(context.Background(), service, metav1.CreateOptions{})
	if err != nil {
		return err
	}
	log.Info("Created service for exposing mysql-debug-pod")

	var cmdMetadata InnerPodCommandMetadata
	cmdMetadata.Client = clientset
	cmdMetadata.Command = []string{"bash", "/tmp/script.sh"}
	cmdMetadata.ContainerName = "mysql-debug-container"
	cmdMetadata.Config = config
	cmdMetadata.PodName = "mysql-debug-pod"
	cmdMetadata.Namespace = "default"

	log.Info("Copying important scripts to the pod")
	err = currentPod.CopyToPod("/home/sh4dy/script.sh", "/tmp/script.sh")
	if err != nil {
		return err
	}
	err = currentPod.CopyToPod("/home/sh4dy/dev-stuff/cool-stuff/dbscan/config/rules.toml", "/tmp/rules.toml")
	if err != nil {
		return err
	}
	err = currentPod.CopyToPod("/home/sh4dy/dev-stuff/cool-stuff/dbscan/config/scanner.toml", "/tmp/scanner.toml")
	if err != nil {
		return err
	}
	log.Info("Waiting for mysql daemon to start..")
	time.Sleep(10 * time.Second)
	err = cmdMetadata.RunCommandWithinPod()
	if err != nil {
		return err
	}
	log.Info("Successfully loaded the backup into the database")
	log.Info("Listing databases")
	var creds database.DbCreds
	creds.Username = "root"
	creds.Password = "cd-debug-pass"
	creds.Ip = "a74f25c6d6a944d2092f5c3cdc59c6e6-1564852950.ap-south-1.elb.amazonaws.com"
	creds.Port = 3306
	creds.Dbname = ""
	log.Info("Listing the databases present in mysql")
	dbs := database.MySqlListDatabases(&creds)
	for _, dbName := range dbs {
		creds.Dbname = dbName
		database.ScanAllMySQLTableData(dbName, &creds)
	}
	// err = podCommandMetadata.RunCommandWithinPod()
	// if err != nil{
	// 	log.Error("Command executor: ",err)
	// }

	return nil
}

// command := []string{"mysqldump", "--password=" + "cd-debug-pass", "<","/tmp/backup.sql"}

// podCommandMetadata := InnerPodCommandMetadata{
// 	ContainerName:"mysql-debug-container",
// 	PodName:"mysql-debug-pod",
// 	Namespace:"default",
// 	Client:clientset,
// 	Config:config,
// 	Command:command,
// }
