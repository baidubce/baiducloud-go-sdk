package aihcsample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/aihc"
)

func ModifyService() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := aihc.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	ResourcePool := &aihc.ResourcePoolConf{
		ResourcePoolId:   util.PtrString(""),
		QueueName:        util.PtrString(""),
		ResourcePoolType: util.PtrString(""),
		ResourcePoolName: util.PtrString(""),
	}
	Storage := &aihc.StorageConf{
		ShmSize: util.PtrInt32(int32(0)),
		Volumns: []*aihc.VolumnConf{},
	}
	Access := &aihc.AccessConf{
		PublicAccess: util.PtrBool(false),
		Eip:          util.PtrString(""),
		AiGateway: &aihc.AiGatewayConf{
			EnableAuth: util.PtrBool(false),
			AigwId:     util.PtrString(""),
			AigwName:   util.PtrString(""),
			Strategy:   util.PtrString(""),
			Version:    util.PtrString(""),
			Protocol:   util.PtrString(""),
		},
		NetworkType:        util.PtrString(""),
		BlbId:              util.PtrString(""),
		ServiceLabels:      nil,
		ServiceAnnotations: nil,
	}
	Log := &aihc.LogConf{
		Persistent: util.PtrBool(false),
	}
	Deploy := &aihc.DeployConf{
		CanaryStrategy: &aihc.CanaryStrategyConf{
			MaxSurge:       util.PtrInt32(int32(0)),
			MaxUnavailable: util.PtrInt32(int32(0)),
		},
		Schedule: &aihc.ScheduleConf{
			Priority: util.PtrString(""),
		},
	}
	Misc := &aihc.Misc{
		PodLabels:      nil,
		PodAnnotations: nil,
		GracePeriodSec: util.PtrInt32(int32(0)),
		FedPodsPerIns:  util.PtrInt32(int32(0)),
		EnableRDMA:     util.PtrBool(false),
		PdMode: &aihc.PDMode{
			Enable: util.PtrBool(false),
			Arch:   util.PtrString(""),
			Role:   util.PtrString(""),
		},
		KvCache: &aihc.KVCache{
			Enable: util.PtrBool(false),
		},
		Mig: &aihc.MigConf{
			Enable:     util.PtrBool(false),
			CardLabel:  util.PtrString(""),
			GpuProduct: util.PtrString(""),
		},
	}
	Hpa := &aihc.HPAConf{
		TimeBased: &aihc.TimeBasedScaleConf{
			Enable: util.PtrBool(false),
			Items:  []*aihc.TimeBasedScaleInfo{},
		},
		MetricBased: &aihc.MetricBasedScaleConf{
			Enable:       util.PtrBool(false),
			MinInstances: util.PtrInt32(int32(0)),
			MaxInstances: util.PtrInt32(int32(0)),
			ScaleIndicators: &aihc.ScaleIndicators{
				DefaultIndicators: nil,
				CustomIndicators:  nil,
			},
			ScaleOutDuration: util.PtrInt32(int32(0)),
			ScaleInDuration:  util.PtrInt32(int32(0)),
		},
	}
	LlmScheduler := &aihc.LlmSchedulerConf{
		Enable:   util.PtrBool(false),
		Replicas: util.PtrInt32(int32(0)),
		ResourceSpec: &aihc.SchedResSpec{
			Cpus:   util.PtrInt32(int32(0)),
			Memory: util.PtrInt32(int32(0)),
		},
		Policy: util.PtrString(""),
		PdPolicy: &aihc.PdSchedPolicy{
			PrefillPolicy: util.PtrString(""),
			DecodePolicy:  util.PtrString(""),
		},
		InferEngine: util.PtrString(""),
	}
	AlertConf := &aihc.AlertConf{
		NotifyRuleId: util.PtrString(""),
		InsPendingAlert: &aihc.InsPendingAlertConf{
			Enable:      util.PtrBool(false),
			DurationMin: util.PtrInt32(int32(0)),
		},
	}
	modifyServiceRequest := &aihc.ModifyServiceRequest{
		ServiceId:       util.PtrString(""),
		Description:     util.PtrString(""),
		Name:            util.PtrString(""),
		AcceleratorType: util.PtrString(""),
		WorkloadType:    util.PtrString(""),
		InstanceCount:   util.PtrInt32(int32(0)),
		ResourcePool:    ResourcePool,
		Storage:         Storage,
		Containers:      []*aihc.ContainerConf{},
		Access:          Access,
		Log:             Log,
		Deploy:          Deploy,
		Misc:            Misc,
		Hpa:             Hpa,
		LlmScheduler:    LlmScheduler,
		AlertConf:       AlertConf,
		GroupName:       util.PtrString(""),
		RoleName:        util.PtrString(""),
	}
	result, err := client.ModifyService(modifyServiceRequest)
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
