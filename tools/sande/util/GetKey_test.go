package util

import (
	"encoding/base64"
	"encoding/pem"
	"io/ioutil"
	"testing"
)

func TestA(t *testing.T){
	key, _ := ioutil.ReadFile("./yop_rsa_private_key.pem")

	block, _ := pem.Decode(key)
	if block == nil {
		t.Log("block is nil")
		return
	}
	t.Logf("data:%s",base64.StdEncoding.EncodeToString(block.Bytes))
}
