package agentworkssample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/agentworks"
	"io"
)

func SubscribeSessionEvents() {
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
	subscribeSessionEventsRequest := &agentworks.SubscribeSessionEventsRequest{
		SessionId: util.PtrString(""),
		Text:      util.PtrString(""),
		EnvVars:   nil,
		FileIds:   []*string{},
	}
	result, err := client.SubscribeSessionEvents(subscribeSessionEventsRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	defer result.Close()
	data, err := io.ReadAll(result.Body)
	if err != nil {
		fmt.Println("read stream failed:", err)
		return
	}
	fmt.Println(string(data))
}
