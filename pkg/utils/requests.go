package utils

import (
	"bytes"
	"net/http"
)

type PostInfo struct{
	Url string;
	Headers map[string]string;
	RequestBody []byte;
}

func (postInfo* PostInfo)CreatePostRequest()(*http.Response,error){
	client := &http.Client{}
	req,err := http.NewRequest("POST",postInfo.Url,bytes.NewBuffer(postInfo.RequestBody))
	if err != nil{
		return nil,err
	}
	for key,value := range postInfo.Headers{
		req.Header.Set(key,value)
		req.Header.Set("Content-Type","application/json")
	}
	resp,err := client.Do(req)
	if err != nil{
		return nil,err
	}
	defer resp.Body.Close()
	return resp,nil
}