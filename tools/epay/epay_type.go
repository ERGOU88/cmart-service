package epay

import(
	"encoding/json"
)

type PayParam interface {
	// 用于提供访问的 method
	APIName() string

	// 返回参数列表
	Params() map[string]interface{}
}

// 结构->MAP
// sType 0 小写 1 大写
func structToMap(obj interface{}, sType int) map[string]interface{} {
	bts, _ := json.Marshal(obj)
	//t := reflect.TypeOf(obj)
	//if t.Kind() != reflect.Struct {
	//	return nil
	//}
	//v := reflect.ValueOf(obj)
	//var data = make(map[string]interface{})
	//for i := 0; i < t.NumField(); i++ {
	//	f := t.Field(i)
	//	name := f.Tag.Get("json")
	//	if name == "" {
	//		name = f.Name
	//	}
	//
	//	if sType == 1 {
	//		name = strings.ToUpper(name)
	//	} else {
	//		name = strings.ToLower(name)
	//	}
	//
	//	if name == "amount" {
	//		data[name] = v.Field(i).Int()
	//	}
	//
	//	if name == "payment_type" {
	//		data[name] = v.Field(i).Int()
	//	} else {
	//		data[name] = v.Field(i).String()
	//	}
	//
	//}
	var result map[string]interface{}
	if err := json.Unmarshal(bts, &result); err != nil {
		return nil
	}

	return result
}
