package util

import (
	"io/ioutil"
	"net/http"
	"strings"
	"time"
)

func Do(api, uri, jsonData string) ([]byte, error) {

	client := http.DefaultClient
	client.Timeout = 5 * time.Second
	req, err := http.NewRequest("POST", api + uri, strings.NewReader(jsonData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-type", "application/json;charset=utf-8")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	dataByte, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return dataByte, nil
}
