package mongodbsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/mongodb"
)

func CreateShardSetInstance() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := mongodb.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Billing := &mongodb.Billing{
		PaymentTiming: util.PtrString(""),
		Reservation:   nil,
	}
	createShardSetInstanceRequest := &mongodb.CreateShardSetInstanceRequest{
		ClientToken:          util.PtrString(""),
		Billing:              Billing,
		PurchaseCount:        util.PtrInt32(int32(0)),
		DbInstanceName:       util.PtrString(""),
		StorageEngine:        util.PtrString(""),
		EngineVersion:        util.PtrString(""),
		DbInstanceType:       util.PtrString(""),
		MongosCount:          util.PtrInt32(int32(0)),
		MongosCpuCount:       util.PtrInt32(int32(0)),
		MongosMemoryCapacity: util.PtrInt32(int32(0)),
		ShardCount:           util.PtrInt32(int32(0)),
		ShardCpuCount:        util.PtrInt32(int32(0)),
		ShardMemoryCapacity:  util.PtrInt32(int32(0)),
		ShardStorage:         util.PtrInt32(int32(0)),
		ShardStorageType:     util.PtrString(""),
		AccountPassword:      util.PtrString(""),
		SrcDbInstanceId:      util.PtrString(""),
		BackupId:             util.PtrString(""),
		VpcId:                util.PtrString(""),
		Subnets:              []*mongodb.SubnetModel{},
		RestoreTime:          util.PtrString(""),
		ResGroupId:           util.PtrString(""),
		Tags:                 []*mongodb.TagModel{},
	}
	result, err := client.CreateShardSetInstance(createShardSetInstanceRequest)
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
