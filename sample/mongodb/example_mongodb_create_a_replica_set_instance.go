package mongodbsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/mongodb"
)

func CreateAReplicaSetInstance() {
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
	Subnets := &mongodb.SubnetModel{
		ZoneName: util.PtrString(""),
		SubnetId: util.PtrString(""),
	}
	Tags := &mongodb.TagModel{
		TagKey:   util.PtrString(""),
		TagValue: util.PtrString(""),
	}
	createAReplicaSetInstanceRequest := &mongodb.CreateAReplicaSetInstanceRequest{
		ClientToken:              util.PtrString(""),
		Billing:                  Billing,
		PurchaseCount:            util.PtrInt32(int32(0)),
		DbInstanceName:           util.PtrString(""),
		StorageEngine:            util.PtrString(""),
		EngineVersion:            util.PtrString(""),
		DbInstanceType:           util.PtrString(""),
		DbInstanceCpuCount:       util.PtrInt32(int32(0)),
		DbInstanceMemoryCapacity: util.PtrInt32(int32(0)),
		DbInstanceStorage:        util.PtrInt32(int32(0)),
		AccountPassword:          util.PtrString(""),
		DbInstanceStorageType:    util.PtrString(""),
		VotingMemberNum:          util.PtrInt32(int32(0)),
		ReadonlyNodeNum:          util.PtrInt32(int32(0)),
		SrcDbInstanceId:          util.PtrString(""),
		BackupId:                 util.PtrString(""),
		VpcId:                    util.PtrString(""),
		Subnets:                  Subnets,
		RestoreTime:              util.PtrString(""),
		ResGroupId:               util.PtrString(""),
		Tags:                     Tags,
	}
	result, err := client.CreateAReplicaSetInstance(createAReplicaSetInstanceRequest)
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
