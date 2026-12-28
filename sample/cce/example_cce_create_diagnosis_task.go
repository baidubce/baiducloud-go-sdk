package ccesample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cce"
)

func CreateDiagnosisTask() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cce.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Target := &cce.Target{
		NodeName:  util.PtrString(""),
		Namespace: util.PtrString(""),
		PodName:   util.PtrString(""),
	}
	ExistedOption := &cce.ExistedOption{
		ExistedTask: util.PtrBool(false),
		TaskId:      util.PtrString(""),
	}
	createDiagnosisTaskRequest := &cce.CreateDiagnosisTaskRequest{
		ClusterID:     util.PtrString(""),
		CceType:       util.PtrString(""),
		Target:        Target,
		ExistedOption: ExistedOption,
	}
	result, err := client.CreateDiagnosisTask(createDiagnosisTaskRequest)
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
