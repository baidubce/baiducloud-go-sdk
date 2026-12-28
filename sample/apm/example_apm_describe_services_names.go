package apmsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
)

func DescribeServicesNames() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Tag := &apm.Tag{
		Key:   util.PtrString(""),
		Value: util.PtrString(""),
	}
	describeServicesNamesRequest := &apm.DescribeServicesNamesRequest{
		BeginDatetime: util.PtrString(""),
		EndDatetime:   util.PtrString(""),
		ServiceName:   util.PtrString(""),
		ServiceId:     util.PtrString(""),
		Language:      util.PtrString(""),
		Env:           util.PtrString(""),
		Source:        util.PtrString(""),
		Tag:           Tag,
		OrderBy:       util.PtrString(""),
		Order:         util.PtrString(""),
		MetricFilters: []*apm.MetricFilter{},
	}
	result, err := client.DescribeServicesNames(describeServicesNamesRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
}
