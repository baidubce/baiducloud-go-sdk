package apmsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
)

func CreateEvaluationRun() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	RunStrategy := &apm.EvalRunStrategy{
		Mode:                util.PtrString(""),
		SampleRate:          util.PtrFloat64(float64(0)),
		TotalSampleCount:    util.PtrInt32(int32(0)),
		SampleCount:         util.PtrInt32(int32(0)),
		SamplePeriodSeconds: util.PtrInt32(int32(0)),
		BeginTimestamp:      util.PtrString(""),
		EndTimestamp:        util.PtrString(""),
	}
	createEvaluationRunRequest := &apm.CreateEvaluationRunRequest{
		Name:                 util.PtrString(""),
		EvaluationStrategyId: util.PtrString(""),
		LlmApiId:             util.PtrString(""),
		RunStrategy:          RunStrategy,
	}
	result, err := client.CreateEvaluationRun(createEvaluationRunRequest)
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
