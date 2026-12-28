package apmsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/apm"
)

func PreviewDatasetRecords() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := apm.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	ColumnMapping := &apm.Mapping{
		Input:          []*string{},
		ExpectedOutput: []*string{},
		Metadata:       []*string{},
	}
	previewDatasetRecordsRequest := &apm.PreviewDatasetRecordsRequest{
		ServiceNames:        []*string{},
		Query:               util.PtrString(""),
		Granule:             util.PtrString(""),
		BeginTimestamp:      util.PtrString(""),
		EndTimestamp:        util.PtrString(""),
		ColumnMapping:       ColumnMapping,
		Limit:               util.PtrInt32(int32(0)),
		TraceId:             util.PtrString(""),
		TraceStartTimestamp: util.PtrString(""),
	}
	result, err := client.PreviewDatasetRecords(previewDatasetRecordsRequest)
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
