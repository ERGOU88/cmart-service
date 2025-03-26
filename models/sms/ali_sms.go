package sms

import (
	"cmart-service/server/tools/aliCloud"
	"fmt"
	"errors"
	"encoding/json"
)

const (
	GATEWAY_URL        = "http://dysmsapi.aliyuncs.com/"
	ACCESS_KEY_ID      = ""
	ACCESS_KEY_SECRET  = ""
)

func SendSms(phoneNumbers, signName, templateCode, templateParam string) (string, error) {
	smsClient := aliCloud.New(GATEWAY_URL)
	result, err := smsClient.Execute(ACCESS_KEY_ID, ACCESS_KEY_SECRET, phoneNumbers, signName, templateCode, templateParam)
	if err != nil {
		return "", errors.New("Failed to send Message: " + err.Error())
	}
	
	fmt.Println("Got raw response from server:", string(result.RawResponse))
	resultJson, _ := json.Marshal(result)
	if result.IsSuccessful() {
		fmt.Println("A SMS is sent successfully:", resultJson)
		return "", nil
	}
	
	fmt.Println("Failed to send a SMS:", resultJson)
	return result.Code, errors.New(result.Message)
}
