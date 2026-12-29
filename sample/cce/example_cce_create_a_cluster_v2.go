package ccesample

import (
	"encoding/json"
	"fmt"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/services/cce"
)

func CreateAClusterV2() {
	endpoint := "Your Endpoint"

	// ==== AK/SK 鉴权 ====
	ak, sk := "Your Ak", "Your Sk"
	client, err := cce.NewClient(ak, sk, endpoint)

	if err != nil {
		fmt.Println("create client err:", err)
		return
	}
	Cluster := &cce.ClusterSpec{
		ClusterID:      util.PtrString(""),
		ClusterName:    util.PtrString(""),
		ClusterType:    util.PtrString(""),
		Description:    util.PtrString(""),
		K8sVersion:     util.PtrString(""),
		RuntimeType:    util.PtrString(""),
		RuntimeVersion: util.PtrString(""),
		VpcID:          util.PtrString(""),
		VpcCIDR:        util.PtrString(""),
		VpcCIDRIPv6:    util.PtrString(""),
		Plugins:        []*string{},
		MasterConfig: &cce.MasterConfig{
			MasterType:                 util.PtrString(""),
			ClusterHA:                  util.PtrInt32(int32(0)),
			ClusterBLBVPCSubnetID:      util.PtrString(""),
			ManagedClusterMasterOption: nil,
			ExposedPublic:              util.PtrBool(false),
		},
		ContainerNetworkConfig: &cce.ContainerNetworkConfig{
			Mode:                 util.PtrString(""),
			IpVersion:            util.PtrString(""),
			LbServiceVPCSubnetID: util.PtrString(""),
			NodePortRangeMin:     util.PtrInt32(int32(0)),
			NodePortRangeMax:     util.PtrInt32(int32(0)),
			ClusterPodCIDR:       util.PtrString(""),
			ClusterIPServiceCIDR: util.PtrString(""),
			MaxPodsPerNode:       util.PtrInt32(int32(0)),
			KubeProxyMode:        util.PtrString(""),
		},
		K8sCustomConfig: &cce.K8SCustomConfig{
			KubeAPIQPS:   util.PtrInt32(int32(0)),
			KubeAPIBurst: util.PtrInt32(int32(0)),
		},
		PluginsConfig:          util.PtrString(""),
		ForbidDelete:           util.PtrBool(false),
		ResourceChargingOption: nil,
		AuthenticateMode:       util.PtrString(""),
		Tags:                   []*cce.Tag{},
	}
	Options := &cce.CreateClusterOptions{
		SkipNetworkCheck: util.PtrBool(false),
	}
	createAClusterV2Request := &cce.CreateAClusterV2Request{
		Cluster: Cluster,
		Masters: []*cce.InstanceSet{},
		Nodes:   []*cce.InstanceSet{},
		Options: Options,
	}
	result, err := client.CreateAClusterV2(createAClusterV2Request)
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
