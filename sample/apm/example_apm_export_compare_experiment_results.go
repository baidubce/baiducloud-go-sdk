package apmsample

import (
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
	"io"
	"os"
)

func ExportCompareExperimentResults() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	exportCompareExperimentResultsRequest := &apm.ExportCompareExperimentResultsRequest{
		BaseExperimentRunId:    util.PtrString(""),
		CompareExprimentRunIds: []*string{},
		DatasetRecordId:        util.PtrString(""),
		State:                  util.PtrString(""),
		EvaluationState:        util.PtrString(""),
		EvaluationResults:      []*apm.ExperimentScoreRange{},
		EvaluationResultsDelta: []*apm.ExperimentScoreDelta{},
		DatasetRecords:         []*apm.Filter{},
		ExportFormat:           util.PtrString(""),
		ExportContents:         []*string{},
	}
	result, err := client.ExportCompareExperimentResults(exportCompareExperimentResultsRequest)
	if err != nil {
		// 此处仅做打印展示，请谨慎对待异常处理，在工程项目中切勿直接忽略异常。
		fmt.Println("request failed:", err)
		return
	}
	defer result.ObjectContent.Close()
	io.Copy(os.Stdout, result.ObjectContent)
}
