package k8s

import (
	"context"

	v1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)


func CreateClient(kubeconfigPath string)(*kubernetes.Clientset,error){
	kubeconfig,err := clientcmd.BuildConfigFromFlags("",kubeconfigPath)
	if err != nil{
		return nil,err
	}
	clientset,err := kubernetes.NewForConfig(kubeconfig)
	if err != nil{
		return nil,err
	}
	return clientset,nil
}
func GetNamespaces(client* kubernetes.Clientset)([]string,error){
	var namespaceNames []string
	systemNamespaces := map[string]bool{
		"kube-system":true,
		"kube-public":true,
		"kube-node-lease":true,
		"kube-ingress":true,
		"kube-storage":true,
	}
	listOptions := metaV1.ListOptions{}
	namespaces,err := client.CoreV1().Namespaces().List(context.Background(),listOptions)
	if err != nil{
		return nil,err
	}
	for _,namespace := range namespaces.Items{
		if systemNamespaces[namespace.Name]{
			continue
		}
		namespaceNames = append(namespaceNames,namespace.Name)
	}
	return namespaceNames,nil
}

func GetPods(client* kubernetes.Clientset,namespace string)(*v1.PodList,error){
	listOptions := metaV1.ListOptions{}
	pods,err := client.CoreV1().Pods(namespace).List(context.Background(),listOptions)
	if err != nil{
		return nil,err
	}
	return pods,nil
}