package sign

import (
	"testing"
)


func TestCheck(t *testing.T) {
	str := "/api/v1/client/init&AppId=mj4mQaLp&Timestamp=1658118980&Version=0.0.0.1"
	t.Logf("%v", verifySign(str, "mj4mQaLp", "67e4e1d4f91c01526012f2c3b51c80b6"))
}
