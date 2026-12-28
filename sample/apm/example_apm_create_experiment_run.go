package apmsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
)

func CreateExperimentRun() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Target := &apm.ExperimentTarget{
		Agent: &apm.ExperimentAgent{
			Id:      util.PtrString(""),
			Method:  util.PtrString(""),
			Headers: nil,
			Body:    util.PtrString(""),
		},
		Llm: &apm.ExperimentLLM{
			Id: util.PtrString(""),
			ModelParameters: &apm.ExperimentModelParameters{
				Temperature:      util.PtrFloat64(float64(0)),
				TopP:             util.PtrFloat64(float64(0)),
				PresencePenalty:  util.PtrFloat64(float64(0)),
				FrequencyPenalty: util.PtrFloat64(float64(0)),
				MaxTokens:        util.PtrInt32(int32(0)),
				TopK:             util.PtrInt32(int32(0)),
				StopSequences:    []*string{},
			},
			PromptTemplate: []*apm.PromptMessage{},
		},
	}
	createExperimentRunRequest := &apm.CreateExperimentRunRequest{
		ExperimentStrategyId: util.PtrString(""),
		Name:                 util.PtrString(""),
		ExecuteType:          util.PtrString(""),
		Target:               Target,
	}
	result, err := client.CreateExperimentRun(createExperimentRunRequest)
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
