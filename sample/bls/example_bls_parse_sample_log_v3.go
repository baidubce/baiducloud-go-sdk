package blssample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/bls"
)

func ParseSampleLogV3() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := bls.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	ProcessConfig := &bls.ProcessConfig{
		SampleLog:        util.PtrString(""),
		Regex:            util.PtrString(""),
		Separator:        util.PtrString(""),
		Quote:            util.PtrString(""),
		KvKeyIndex:       util.PtrInt32(int32(0)),
		KvValueIndex:     util.PtrInt32(int32(0)),
		Renames:          []*bls.RenamePair{},
		Collect:          []*bls.FieldRegexRule{},
		Drop:             []*bls.FieldRegexRule{},
		Field:            util.PtrString(""),
		Mode:             util.PtrString(""),
		Match:            util.PtrString(""),
		Replacement:      util.PtrString(""),
		Result:           util.PtrString(""),
		Key:              util.PtrString(""),
		Iv:               util.PtrString(""),
		PadStyle:         util.PtrString(""),
		InputFormat:      util.PtrString(""),
		OutputFormat:     util.PtrString(""),
		CustomSeparator:  util.PtrString(""),
		Keys:             util.PtrString(""),
		DataType:         util.PtrString(""),
		DiscardOnFailure: util.PtrBool(false),
		KeepOriginal:     util.PtrBool(false),
	}
	parseSampleLogV3Request := &bls.ParseSampleLogV3Request{
		Parse:         util.PtrString(""),
		ProcessType:   util.PtrString(""),
		ProcessConfig: ProcessConfig,
	}
	result, err := client.ParseSampleLogV3(parseSampleLogV3Request)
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
