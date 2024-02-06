package k8s

import (
	v1 "k8s.io/api/core/v1"
)

func GetPodEnvironmentVariables(pod* v1.Pod)(map[string]string,error){
	envVars := make(map[string]string)

	for _,container := range pod.Spec.Containers{
		for _,envVar := range container.Env{
			envVars[envVar.Name] = envVar.Value
		}		
	}
	return envVars,nil
}