package apmsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
)

func ValidateEvaluationLLMApi() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	validateEvaluationLLMApiRequest := &apm.ValidateEvaluationLLMApiRequest{
		Protocol:       util.PtrString(""),
		Endpoint:       util.PtrString(""),
		ApiKey:         util.PtrString(""),
		ModelName:      util.PtrString(""),
		TimeoutSeconds: util.PtrFloat64(float64(0)),
	}
	result, err := client.ValidateEvaluationLLMApi(validateEvaluationLLMApiRequest)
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
