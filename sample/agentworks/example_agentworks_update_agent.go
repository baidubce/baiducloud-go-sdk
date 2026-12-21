package agentworkssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/agentworks"
)

func UpdateAgent() {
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
	Metadata := &agentworks.Metadata{
		Name:        util.PtrString(""),
		Description: util.PtrString(""),
	}
	Spec := &agentworks.Spec{
		HarnessType:    util.PtrString(""),
		HarnessVersion: util.PtrString(""),
		Model: &agentworks.Model{
			ModelId: util.PtrString(""),
			Params: &agentworks.ModelParams{
				Temperature: util.PtrFloat64(float64(0)),
				TopP:        util.PtrFloat64(float64(0)),
			},
		},
		SystemPrompt: util.PtrString(""),
		Skills:       []*string{},
		SetupScript:  util.PtrString(""),
		Capabilities: []*string{},
		Limits: &agentworks.Limits{
			MaxLifetime: util.PtrString(""),
			IdleTimeout: util.PtrString(""),
			MaxTurns:    util.PtrInt32(int32(0)),
		},
		Network: &agentworks.Network{
			AllowInternetAccess: util.PtrBool(false),
			AllowOut:            []*string{},
			DenyOut:             []*string{},
			CrossVpc: &agentworks.CrossVPC{
				VpcId:           util.PtrString(""),
				SubnetId:        util.PtrString(""),
				SecurityGroupId: util.PtrString(""),
				RouteAllTraffic: util.PtrBool(false),
			},
		},
		MemorySpaces: []*agentworks.MemorySpaceBinding{},
		McpServers:   []*string{},
		HarnessConfig: &agentworks.HarnessConfig{
			Tools: &agentworks.ToolsConfig{
				Builtin: []*string{},
				Deny:    []*string{},
				Bash:    nil,
			},
		},
	}
	updateAgentRequest := &agentworks.UpdateAgentRequest{
		AgentId:  util.PtrString(""),
		Metadata: Metadata,
		Spec:     Spec,
	}
	result, err := client.UpdateAgent(updateAgentRequest)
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
