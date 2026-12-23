package rabbitmqsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/rabbitmq"
)

func CreateCluster() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	// ak, sk := "Your Ak", "Your Sk"
	// client, err := rabbitmq.NewClient(ak, sk, endpoint)

	// ==== AccessToken 鉴权（API Key / Secret Key 换取 AccessToken）====
	// apiKey, secretKey := "Your ApiKey", "Your SecretKey"
	// client, err := rabbitmq.NewClientWithAccessToken(apiKey, secretKey, endpoint)

	// ==== API Key 鉴权 ====
	apiKey := "Your ApiKey"
	client, err := rabbitmq.NewClientWithApiKey(apiKey, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Provisioned := &rabbitmq.Provisioned{
		RabbitmqVersion:     util.PtrString(""),
		VpcId:               util.PtrString(""),
		SubnetIds:           []*string{},
		SecurityGroupIds:    []*string{},
		NodeType:            util.PtrString(""),
		NumberOfBrokerNodes: util.PtrInt32(int32(0)),
		DeploySetEnabled:    util.PtrBool(false),
		StorageType:         util.PtrString(""),
		StorageSize:         util.PtrInt32(int32(0)),
		PublicAccessEnabled: util.PtrBool(false),
		EncryptionInTransit: []*string{},
		AdminPassword:       util.PtrString(""),
		Billing: &rabbitmq.Billing{
			Payment:             util.PtrString(""),
			TimeLength:          util.PtrInt32(int32(0)),
			TimeUnit:            util.PtrString(""),
			AutoRenewEnabled:    util.PtrBool(false),
			AutoRenewTimeLength: util.PtrInt32(int32(0)),
			AutoRenewTimeUnit:   util.PtrString(""),
			CouponIds:           []*string{},
			IsAutoPay:           util.PtrBool(false),
		},
	}
	createClusterRequest := &rabbitmq.CreateClusterRequest{
		Name:         util.PtrString(""),
		Description:  util.PtrString(""),
		Mode:         util.PtrString(""),
		RabbitmqType: util.PtrString(""),
		Provisioned:  Provisioned,
		Tags:         []*rabbitmq.Tag{},
	}
	result, err := client.CreateCluster(createClusterRequest)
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
