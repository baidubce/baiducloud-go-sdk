package blssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/bls"
)

func AsyncSearch() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := bls.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Sort := make(map[string]map[string]string)
	Highlight := &bls.Highlight{
		PreTags:  []*string{},
		PostTags: []*string{},
	}
	asyncSearchRequest := &bls.AsyncSearchRequest{
		Name:        util.PtrString(""),
		Query:       nil,
		Aggs:        nil,
		Fields:      []*string{},
		Sort:        &Sort,
		SearchAfter: []*string{},
		Highlight:   Highlight,
		Size:        util.PtrInt32(int32(0)),
	}
	result, err := client.AsyncSearch(asyncSearchRequest)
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
