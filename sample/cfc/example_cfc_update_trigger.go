package cfcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cfc"
)

func UpdateTrigger() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cfc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Data := &cfc.RelationConfiguration{
		Name:              util.PtrString(""),
		GroupID:           util.PtrString(""),
		ApiName:           util.PtrString(""),
		ApiID:             util.PtrString(""),
		GroupName:         util.PtrString(""),
		FunctionBrn:       util.PtrString(""),
		Method:            util.PtrString(""),
		AuthConfig:        util.PtrString(""),
		Protocol:          util.PtrString(""),
		DeployStage:       util.PtrString(""),
		StageTag:          []*string{},
		EndpointPrefix:    util.PtrString(""),
		Description:       util.PtrString(""),
		ResourcePath:      util.PtrString(""),
		AuthType:          util.PtrString(""),
		IsBinary:          util.PtrBool(false),
		InternetForbidden: util.PtrBool(false),
		JwtConfig: &cfc.TriggerJwtConfig{
			Jwks: &cfc.TriggerJwks{
				Keys: []*cfc.TriggerJwk{},
			},
			TokenExtractors: []*cfc.TriggerTokenExtractor{},
			ClaimMapping:    []*cfc.TriggerClaimMapping{},
			PathMatchMode:   util.PtrString(""),
			PathPatterns:    []*string{},
		},
		BearerConfig: &cfc.TriggerBearerConfig{
			Tokens:        []*cfc.TriggerBearerToken{},
			PathMatchMode: util.PtrString(""),
			PathPatterns:  []*string{},
		},
		Brn:                util.PtrString(""),
		EventType:          nil,
		Resource:           util.PtrString(""),
		Status:             util.PtrString(""),
		Prefix:             util.PtrString(""),
		Suffix:             util.PtrString(""),
		Domains:            []*string{},
		Domain:             util.PtrString(""),
		Path:               util.PtrString(""),
		Remark:             util.PtrString(""),
		Enabled:            util.PtrString(""),
		Input:              util.PtrString(""),
		ScheduleExpression: util.PtrString(""),
		InstanceId:         util.PtrString(""),
		McpServiceName:     util.PtrString(""),
		AccessPath:         util.PtrString(""),
		UpstreamPath:       util.PtrString(""),
		AuthEnabled:        util.PtrBool(false),
		AllowedConsumers:   []*string{},
		McpServiceType:     util.PtrString(""),
		McpProtocol:        util.PtrString(""),
		McpServerHosts:     []*string{},
		CreateTime:         util.PtrString(""),
		LogStreamName:      util.PtrString(""),
		Logrecord:          util.PtrString(""),
		TriggerInterval:    util.PtrString(""),
	}
	updateTriggerRequest := &cfc.UpdateTriggerRequest{
		RelationId: util.PtrString(""),
		Sid:        util.PtrString(""),
		Target:     util.PtrString(""),
		Source:     util.PtrString(""),
		Data:       Data,
	}
	result, err := client.UpdateTrigger(updateTriggerRequest)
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
