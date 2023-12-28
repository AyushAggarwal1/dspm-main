package utils

import "os"


func DetectRoot()bool{
	return os.Getuid()==0
}