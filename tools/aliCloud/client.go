package aliCloud

import (
	"encoding/json"
	"io/ioutil"
	"net/http"
)

type SmsClient struct {
	Request    *ALiYunCommunicationRequest
	GatewayUrl string
	Client     *http.Client
}

func New(gatewayUrl string) *SmsClient {
	smsClient := new(SmsClient)
	smsClient.Request = &ALiYunCommunicationRequest{}
	smsClient.GatewayUrl = gatewayUrl
	smsClient.Client = &http.Client{}
	return smsClient
}

func (smsClient *SmsClient) Execute(accessKeyId, accessKeySecret, phoneNumbers, signName, templateCode, templateParam string) (*Response, error) {
	err := smsClient.Request.SetParamsValue(accessKeyId, phoneNumbers, signName, templateCode, templateParam)
	if err != nil {
		return nil, err
	}
	endpoint, err := smsClient.Request.BuildSmsRequestEndpoint(accessKeySecret, smsClient.GatewayUrl)
	if err != nil {
		return nil, err
	}
	
	request, _ := http.NewRequest("GET", endpoint, nil)
	response, err := smsClient.Client.Do(request)
	if err != nil {
		return nil, err
	}
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	
	result := new(Response)
	err = json.Unmarshal(body, result)
	
	result.RawResponse = body
	return result, err
}
