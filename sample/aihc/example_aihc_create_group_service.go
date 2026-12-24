package aihcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/aihc"
)

func CreateGroupService() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := aihc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	AiGateway := &aihc.GroupAiGatewayConf{
		AigwId:     util.PtrString(""),
		EnableAuth: util.PtrBool(false),
		Strategy:   util.PtrString(""),
		AigwName:   util.PtrString(""),
		Version:    util.PtrString(""),
		Protocol:   util.PtrString(""),
	}
	LlmScheduler := &aihc.LlmSchedulerConf{
		Enable:   util.PtrBool(false),
		Replicas: util.PtrInt32(int32(0)),
		ResourceSpec: &aihc.SchedResSpec{
			Cpus:   util.PtrInt32(int32(0)),
			Memory: util.PtrInt32(int32(0)),
		},
		Policy: util.PtrString(""),
		PdPolicy: &aihc.PdSchedPolicy{
			PrefillPolicy: util.PtrString(""),
			DecodePolicy:  util.PtrString(""),
		},
		InferEngine: util.PtrString(""),
	}
	PublicModel := &aihc.PublicModelConf{
		Enable:   util.PtrBool(false),
		ModelId:  util.PtrString(""),
		Engine:   util.PtrString(""),
		Scenario: util.PtrString(""),
	}
	createGroupServiceRequest := &aihc.CreateGroupServiceRequest{
		ClientToken:  util.PtrString(""),
		GroupName:    util.PtrString(""),
		AiGateway:    AiGateway,
		Roles:        []*aihc.GroupRoleConf{},
		LlmScheduler: LlmScheduler,
		Description:  util.PtrString(""),
		PublicModel:  PublicModel,
	}
	result, err := client.CreateGroupService(createGroupServiceRequest)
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
