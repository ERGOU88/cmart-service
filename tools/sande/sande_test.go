package sandepay

import (
	"testing"
	"time"
	"fmt"
)

func TestModifyAccount(t *testing.T) {
	sande := NewSandeAccountClient("./public.pem", "./private.pem",
		"68888TS120900", false)
	err, str := sande.ModifyAccountStatus(fmt.Sprint(time.Now().Unix()), "20000481", "", "")
	t.Logf("err:%s, str:%s", err, str)
	
}
