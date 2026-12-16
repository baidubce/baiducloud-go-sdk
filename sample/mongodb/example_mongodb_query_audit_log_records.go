package mongodbsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/mongodb"
)

func QueryAuditLogRecords() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := mongodb.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	queryAuditLogRecordsRequest := &mongodb.QueryAuditLogRecordsRequest{
		InstanceId: util.PtrString(""),
		StartTime:  util.PtrString(""),
		EndTime:    util.PtrString(""),
		Limit:      util.PtrString(""),
		OpType:     util.PtrString(""),
		Database:   util.PtrString(""),
		Collection: util.PtrString(""),
		User:       util.PtrString(""),
		RemoteIp:   util.PtrString(""),
	}
	result, err := client.QueryAuditLogRecords(queryAuditLogRecordsRequest)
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
