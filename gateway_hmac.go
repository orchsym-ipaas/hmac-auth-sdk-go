package main

import (
	"fmt"
	"io"
	"net/http"
	"hmac_auth_sdk/hmac"
)

func main() {
	urlStr := "http://orchsym-gateway.baishancloud.com/env-101/por-17834/propath/bsy/get"
	username := "orchsym"
	secret := "1gPbdm6uNJiv7fIteGoIKwm29HxMfP8m"
	method := "GET"
	
	headers, err := hmac.GenerateRequestHeaders(username, secret, method, urlStr)
	
	
	if err != nil {
		fmt.Printf("Error generating headers: %v\n", err)
		return
	}
	
	fmt.Println("Generated Headers:")
	for key, value := range headers {
		fmt.Printf("%s: %s\n", key, value)
	}
	

	client := &http.Client{}
	req, err := http.NewRequest(method, urlStr, nil)
	if err != nil {
		panic(err)
	}
	
	for key, value := range headers {
		req.Header.Add(key, value)
	}
	
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}
	
	fmt.Println("Response:", string(body))
}