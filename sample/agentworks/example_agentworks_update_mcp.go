package agentworkssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/agentworks"
)

func UpdateMcp() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	// ak, sk := "Your Ak", "Your Sk"
	// client, err := agentworks.NewClient(ak, sk, endpoint)

	// ==== AccessToken 鉴权（API Key / Secret Key 换取 AccessToken）====
	// apiKey, secretKey := "Your ApiKey", "Your SecretKey"
	// client, err := agentworks.NewClientWithAccessToken(apiKey, secretKey, endpoint)

	// ==== API Key 鉴权 ====
	apiKey := "Your ApiKey"
	client, err := agentworks.NewClientWithApiKey(apiKey, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Remote := &agentworks.McpRemote{
		Transport: util.PtrString(""),
		Url:       util.PtrString(""),
		Headers:   []*agentworks.KeyValue{},
	}
	Local := &agentworks.McpLocal{
		Command: util.PtrString(""),
		Args:    []*string{},
		Env:     []*agentworks.KeyValue{},
	}
	updateMcpRequest := &agentworks.UpdateMcpRequest{
		McpId:       util.PtrString(""),
		Version:     util.PtrInt64(int64(0)),
		Description: util.PtrString(""),
		Enabled:     util.PtrBool(false),
		Remote:      Remote,
		Local:       Local,
	}
	result, err := client.UpdateMcp(updateMcpRequest)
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
