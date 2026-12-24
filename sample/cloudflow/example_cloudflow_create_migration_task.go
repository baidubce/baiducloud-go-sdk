package cloudflowsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cloudflow"
)

func CreateMigrationTask() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cloudflow.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	SourceConfig := &cloudflow.SourceConfig{
		Provider:        util.PtrString(""),
		Ak:              util.PtrString(""),
		Sk:              util.PtrString(""),
		SessionToken:    util.PtrString(""),
		Endpoint:        util.PtrString(""),
		Region:          util.PtrString(""),
		Bucket:          util.PtrString(""),
		Prefixes:        []*string{},
		ObjectBeginTime: util.PtrInt32(int32(0)),
		ObjectEndTime:   util.PtrInt32(int32(0)),
		UrlList:         util.PtrString(""),
		KeepPath:        util.PtrInt32(int32(0)),
		ShareCode:       util.PtrString(""),
		ShareLink:       util.PtrString(""),
		AppID:           util.PtrString(""),
		SpaceToken:      util.PtrString(""),
	}
	DestinationConfig := &cloudflow.DestinationConfig{
		Ak:           util.PtrString(""),
		Sk:           util.PtrString(""),
		SessionToken: util.PtrString(""),
		Bucket:       util.PtrString(""),
		Prefix:       util.PtrString(""),
		Region:       util.PtrString(""),
		Acl:          util.PtrString(""),
		StorageClass: util.PtrString(""),
		Endpoint:     util.PtrString(""),
		Provider:     util.PtrString(""),
		RenameMode:   util.PtrString(""),
		AppID:        util.PtrString(""),
		SpaceToken:   util.PtrString(""),
	}
	MigrationType := &cloudflow.MigrationType{
		CloudflowType:               util.PtrString(""),
		IncreaseScanIntervalInHours: util.PtrInt32(int32(0)),
		IncreaseTimes:               util.PtrInt32(int32(0)),
	}
	DailySchedule := &cloudflow.DailySchedule{
		Start: util.PtrString(""),
		End:   util.PtrString(""),
	}
	ValidationMethodConfig := &cloudflow.ValidationMethodConfig{
		EnableCRC64ECMAValidation: util.PtrBool(false),
		EnableMD5Validation:       util.PtrBool(false),
	}
	createMigrationTaskRequest := &cloudflow.CreateMigrationTaskRequest{
		Name:                   util.PtrString(""),
		ScheduleStartTime:      util.PtrInt32(int32(0)),
		Strategy:               util.PtrString(""),
		SourceConfig:           SourceConfig,
		DestinationConfig:      DestinationConfig,
		Qps:                    util.PtrInt32(int32(0)),
		PerformanceSetting:     []*cloudflow.PerformanceSetting{},
		NotIncludeContent:      []*string{},
		MigrationType:          MigrationType,
		MigrationMode:          util.PtrString(""),
		DailySchedule:          DailySchedule,
		ValidationMethodConfig: ValidationMethodConfig,
		AgentName:              util.PtrString(""),
	}
	result, err := client.CreateMigrationTask(createMigrationTaskRequest)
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
