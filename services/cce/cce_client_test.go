package cce

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"

	"github.com/baidubce/baiducloud-go-sdk/core/util"
	"github.com/baidubce/baiducloud-go-sdk/core/util/log"
)

var (
	CCE_CLIENT *Client
)

// For security reason, ak/sk should not hard write here.
type Conf struct {
	AK       string
	SK       string
	Endpoint string
}

func init() {
	_, f, _, _ := runtime.Caller(0)
	conf := filepath.Join(filepath.Dir(f), "config.json")
	fp, err := os.Open(conf)
	if err != nil {
		log.Fatal("config json file of ak/sk not given:", conf)
		os.Exit(1)
	}
	decoder := json.NewDecoder(fp)
	confObj := &Conf{}
	decoder.Decode(confObj)

	// ==== AK/SK 鉴权 ====
	CCE_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

	log.SetLogLevel(log.WARN)
}

// ExpectEqual is the helper function for test each case
func ExpectEqual(alert func(format string, args ...interface{}),
	expected interface{}, actual interface{}) bool {
	expectedValue, actualValue := reflect.ValueOf(expected), reflect.ValueOf(actual)
	equal := false
	switch {
	case expected == nil && actual == nil:
		return true
	case expected != nil && actual == nil:
		equal = expectedValue.IsNil()
	case expected == nil && actual != nil:
		equal = actualValue.IsNil()
	default:
		if actualType := reflect.TypeOf(actual); actualType != nil {
			if expectedValue.IsValid() && expectedValue.Type().ConvertibleTo(actualType) {
				equal = reflect.DeepEqual(expectedValue.Convert(actualType).Interface(), actual)
			}
		}
	}
	if !equal {
		_, file, line, _ := runtime.Caller(1)
		alert("%s:%d: missmatch, expect %v but %v", file, line, expected, actual)
		return false
	}
	return true
}

func TestClient_BatchCreateDiagnosisTasks(t *testing.T) {
	batchCreateDiagnosisTasksRequest := &BatchCreateDiagnosisTasksRequest{
		ClusterID: util.PtrString(""),
		CceType:   util.PtrString(""),
		Targets:   []*Target{},
	}
	result := &BatchCreateDiagnosisTasksResponse{}
	result, err := CCE_CLIENT.BatchCreateDiagnosisTasks(batchCreateDiagnosisTasksRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CheckAuxiliaryIPCIDR(t *testing.T) {
	checkAuxiliaryIPCIDRRequest := &CheckAuxiliaryIPCIDRRequest{
		IpVersion:         util.PtrString(""),
		ContainerCIDR:     util.PtrString(""),
		ContainerCIDRIPv6: util.PtrString(""),
		VpcID:             util.PtrString(""),
		VpcCIDR:           util.PtrString(""),
		VpcCIDRIPv6:       util.PtrString(""),
		IsEBPF:            util.PtrBool(false),
	}
	result := &CheckAuxiliaryIPCIDRResponse{}
	result, err := CCE_CLIENT.CheckAuxiliaryIPCIDR(checkAuxiliaryIPCIDRRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CheckClusterIPCIDR(t *testing.T) {
	checkClusterIPCIDRRequest := &CheckClusterIPCIDRRequest{
		IpVersion:         util.PtrString(""),
		ClusterIPCIDR:     util.PtrString(""),
		ClusterIPCIDRIPv6: util.PtrString(""),
		VpcID:             util.PtrString(""),
		VpcCIDR:           util.PtrString(""),
		VpcCIDRIPv6:       util.PtrString(""),
	}
	result := &CheckClusterIPCIDRResponse{}
	result, err := CCE_CLIENT.CheckClusterIPCIDR(checkClusterIPCIDRRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CheckContainerNetworkCIDR(t *testing.T) {
	checkContainerNetworkCIDRRequest := &CheckContainerNetworkCIDRRequest{
		IpVersion:         util.PtrString(""),
		ClusterIPCIDR:     util.PtrString(""),
		ClusterIPCIDRIPv6: util.PtrString(""),
		ContainerCIDR:     util.PtrString(""),
		ContainerCIDRIPv6: util.PtrString(""),
		MaxPodsPerNode:    util.PtrInt32(int32(0)),
		VpcID:             util.PtrString(""),
		VpcCIDR:           util.PtrString(""),
		VpcCIDRIPv6:       util.PtrString(""),
	}
	result := &CheckContainerNetworkCIDRResponse{}
	result, err := CCE_CLIENT.CheckContainerNetworkCIDR(checkContainerNetworkCIDRRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateAClusterV2(t *testing.T) {
	Cluster := &ClusterSpec{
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
		MasterConfig: &MasterConfig{
			MasterType:                 util.PtrString(""),
			ClusterHA:                  util.PtrInt32(int32(0)),
			ClusterBLBVPCSubnetID:      util.PtrString(""),
			ManagedClusterMasterOption: nil,
			ExposedPublic:              util.PtrBool(false),
		},
		ContainerNetworkConfig: &ContainerNetworkConfig{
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
		K8sCustomConfig: &K8SCustomConfig{
			KubeAPIQPS:   util.PtrInt32(int32(0)),
			KubeAPIBurst: util.PtrInt32(int32(0)),
		},
		PluginsConfig:          util.PtrString(""),
		ForbidDelete:           util.PtrBool(false),
		ResourceChargingOption: nil,
		AuthenticateMode:       util.PtrString(""),
		Tags:                   []*Tag{},
	}
	Options := &CreateClusterOptions{
		SkipNetworkCheck: util.PtrBool(false),
	}
	createAClusterV2Request := &CreateAClusterV2Request{
		Cluster: Cluster,
		Masters: []*InstanceSet{},
		Nodes:   []*InstanceSet{},
		Options: Options,
	}
	result := &CreateAClusterV2Response{}
	result, err := CCE_CLIENT.CreateAClusterV2(createAClusterV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateAShrinkingNodeGroupTaskV2(t *testing.T) {
	DeleteOption := &DeleteOption{
		DeleteResource:      util.PtrBool(false),
		DeleteCDSSnapshot:   util.PtrBool(false),
		MoveOut:             util.PtrBool(false),
		DrainNode:           util.PtrBool(false),
		Rebuild:             util.PtrBool(false),
		BatchRefundResource: util.PtrBool(false),
	}
	createAShrinkingNodeGroupTaskV2Request := &CreateAShrinkingNodeGroupTaskV2Request{
		ClusterID:            util.PtrString(""),
		InstanceGroupID:      util.PtrString(""),
		InstancesToBeRemoved: []*string{},
		K8sNodesToBeRemoved:  []*string{},
		CleanPolicy:          util.PtrString(""),
		DeleteOption:         DeleteOption,
	}
	result := &CreateAShrinkingNodeGroupTaskV2Response{}
	result, err := CCE_CLIENT.CreateAShrinkingNodeGroupTaskV2(createAShrinkingNodeGroupTaskV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateAnAutoscalerV2(t *testing.T) {
	createAnAutoscalerV2Request := &CreateAnAutoscalerV2Request{
		ClusterID: util.PtrString(""),
	}
	result := &CreateAnAutoscalerV2Response{}
	result, err := CCE_CLIENT.CreateAnAutoscalerV2(createAnAutoscalerV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateDiagnosisTask(t *testing.T) {
	Target := &Target{
		NodeName:  util.PtrString(""),
		Namespace: util.PtrString(""),
		PodName:   util.PtrString(""),
	}
	ExistedOption := &ExistedOption{
		ExistedTask: util.PtrBool(false),
		TaskId:      util.PtrString(""),
	}
	createDiagnosisTaskRequest := &CreateDiagnosisTaskRequest{
		ClusterID:     util.PtrString(""),
		CceType:       util.PtrString(""),
		Target:        Target,
		ExistedOption: ExistedOption,
	}
	result := &CreateDiagnosisTaskResponse{}
	result, err := CCE_CLIENT.CreateDiagnosisTask(createDiagnosisTaskRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateExpansionNodeGroupTaskV2(t *testing.T) {
	createExpansionNodeGroupTaskV2Request := &CreateExpansionNodeGroupTaskV2Request{
		ClusterID:       util.PtrString(""),
		InstanceGroupID: util.PtrString(""),
		UpToReplicas:    util.PtrInt32(int32(0)),
		UpReplicas:      util.PtrInt32(int32(0)),
	}
	result := &CreateExpansionNodeGroupTaskV2Response{}
	result, err := CCE_CLIENT.CreateExpansionNodeGroupTaskV2(createExpansionNodeGroupTaskV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateInspection(t *testing.T) {
	createInspectionRequest := &CreateInspectionRequest{
		ClusterID: util.PtrString(""),
	}
	result := &CreateInspectionResponse{}
	result, err := CCE_CLIENT.CreateInspection(createInspectionRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateNodeGroupV2(t *testing.T) {
	InstanceTemplate := &InstanceTemplate{
		MachineType:               util.PtrString(""),
		InstanceType:              util.PtrString(""),
		InstanceName:              util.PtrString(""),
		VpcConfig:                 nil,
		InstanceResource:          nil,
		CheckGPUDriver:            util.PtrBool(false),
		ImageID:                   util.PtrString(""),
		UserData:                  nil,
		InstanceOS:                nil,
		ScaleDownDisabled:         util.PtrBool(false),
		IsOpenHostnameDomain:      util.PtrBool(false),
		NeedEIP:                   util.PtrBool(false),
		EipOption:                 nil,
		IamRole:                   nil,
		DeployCustomConfig:        nil,
		RuntimeType:               util.PtrString(""),
		RuntimeVersion:            util.PtrString(""),
		DeploySetIDs:              []*string{},
		Labels:                    nil,
		Annotations:               nil,
		Tags:                      []*string{},
		Taints:                    []*string{},
		RelationTag:               util.PtrBool(false),
		InstancePreChargingOption: nil,
	}
	ClusterAutoscalerSpec := &ClusterAutoscalerSpec{
		Enabled:              util.PtrBool(false),
		MinReplicas:          util.PtrInt32(int32(0)),
		MaxReplicas:          util.PtrInt32(int32(0)),
		ScalingGroupPriority: util.PtrInt32(int32(0)),
	}
	createNodeGroupV2Request := &CreateNodeGroupV2Request{
		ClusterID:             util.PtrString(""),
		InstanceGroupName:     util.PtrString(""),
		ClusterRole:           util.PtrString(""),
		ShrinkPolicy:          util.PtrString(""),
		UpdatePolicy:          util.PtrString(""),
		CleanPolicy:           util.PtrString(""),
		InstanceTemplate:      InstanceTemplate,
		Replicas:              util.PtrInt32(int32(0)),
		ClusterAutoscalerSpec: ClusterAutoscalerSpec,
	}
	result := &CreateNodeGroupV2Response{}
	result, err := CCE_CLIENT.CreateNodeGroupV2(createNodeGroupV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteCluster(t *testing.T) {
	deleteClusterRequest := &DeleteClusterRequest{
		ClusterID:         util.PtrString(""),
		DeleteResource:    util.PtrBool(false),
		DeleteCDSSnapshot: util.PtrBool(false),
		MoveOut:           util.PtrBool(false),
	}
	result := &DeleteClusterResponse{}
	result, err := CCE_CLIENT.DeleteCluster(deleteClusterRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteNodeGroupV2(t *testing.T) {
	deleteNodeGroupV2Request := &DeleteNodeGroupV2Request{
		ClusterID:          util.PtrString(""),
		InstanceGroupID:    util.PtrString(""),
		DeleteInstances:    util.PtrBool(false),
		ReleaseAllResource: util.PtrBool(false),
	}
	result := &DeleteNodeGroupV2Response{}
	result, err := CCE_CLIENT.DeleteNodeGroupV2(deleteNodeGroupV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteNodesClusterScalingV2(t *testing.T) {
	DeleteOption := &DeleteOption{
		DeleteResource:      util.PtrBool(false),
		DeleteCDSSnapshot:   util.PtrBool(false),
		MoveOut:             util.PtrBool(false),
		DrainNode:           util.PtrBool(false),
		Rebuild:             util.PtrBool(false),
		BatchRefundResource: util.PtrBool(false),
	}
	deleteNodesClusterScalingV2Request := &DeleteNodesClusterScalingV2Request{
		ClusterID:    util.PtrString(""),
		DeleteOption: DeleteOption,
		InstanceIDs:  []*string{},
		ScaleDown:    util.PtrBool(false),
	}
	result := &DeleteNodesClusterScalingV2Response{}
	result, err := CCE_CLIENT.DeleteNodesClusterScalingV2(deleteNodesClusterScalingV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetAdminKubeconfig(t *testing.T) {
	getAdminKubeconfigRequest := &GetAdminKubeconfigRequest{
		ClusterID: util.PtrString(""),
		Type:      util.PtrString(""),
	}
	result := &GetAdminKubeconfigResponse{}
	result, err := CCE_CLIENT.GetAdminKubeconfig(getAdminKubeconfigRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetCluster(t *testing.T) {
	getClusterRequest := &GetClusterRequest{
		ClusterID: util.PtrString(""),
	}
	result := &GetClusterResponse{}
	result, err := CCE_CLIENT.GetCluster(getClusterRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetClusterEventSteps(t *testing.T) {
	getClusterEventStepsRequest := &GetClusterEventStepsRequest{
		ClusterID: util.PtrString(""),
	}
	result := &GetClusterEventStepsResponse{}
	result, err := CCE_CLIENT.GetClusterEventSteps(getClusterEventStepsRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetComponentStatusV2(t *testing.T) {
	getComponentStatusV2Request := &GetComponentStatusV2Request{
		ClusterID: util.PtrString(""),
		Addons:    util.PtrString(""),
	}
	result := &GetComponentStatusV2Response{}
	result, err := CCE_CLIENT.GetComponentStatusV2(getComponentStatusV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetDiagnosisReportDetail(t *testing.T) {
	getDiagnosisReportDetailRequest := &GetDiagnosisReportDetailRequest{
		ClusterID: util.PtrString(""),
		TaskID:    util.PtrString(""),
	}
	result := &GetDiagnosisReportDetailResponse{}
	result, err := CCE_CLIENT.GetDiagnosisReportDetail(getDiagnosisReportDetailRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetInspectionItems(t *testing.T) {
	getInspectionItemsRequest := &GetInspectionItemsRequest{
		ClusterID: util.PtrString(""),
	}
	err := CCE_CLIENT.GetInspectionItems(getInspectionItemsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetInspectionSubscriptionConfig(t *testing.T) {
	getInspectionSubscriptionConfigRequest := &GetInspectionSubscriptionConfigRequest{
		ClusterID: util.PtrString(""),
	}
	result := &GetInspectionSubscriptionConfigResponse{}
	result, err := CCE_CLIENT.GetInspectionSubscriptionConfig(getInspectionSubscriptionConfigRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetLatestReport(t *testing.T) {
	getLatestReportRequest := &GetLatestReportRequest{
		ClusterID: util.PtrString(""),
	}
	result := &GetLatestReportResponse{}
	result, err := CCE_CLIENT.GetLatestReport(getLatestReportRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetNodeDetailsV2(t *testing.T) {
	getNodeDetailsV2Request := &GetNodeDetailsV2Request{
		ClusterID:  util.PtrString(""),
		InstanceID: util.PtrString(""),
	}
	result := &GetNodeDetailsV2Response{}
	result, err := CCE_CLIENT.GetNodeDetailsV2(getNodeDetailsV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetNodeGroupDetailsV2(t *testing.T) {
	getNodeGroupDetailsV2Request := &GetNodeGroupDetailsV2Request{
		ClusterID:       util.PtrString(""),
		InstanceGroupID: util.PtrString(""),
	}
	result := &GetNodeGroupDetailsV2Response{}
	result, err := CCE_CLIENT.GetNodeGroupDetailsV2(getNodeGroupDetailsV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetPackageListV2(t *testing.T) {
	getPackageListV2Request := &GetPackageListV2Request{
		Type:            util.PtrString(""),
		MachineSpecList: []*string{},
	}
	result := &GetPackageListV2Response{}
	result, err := CCE_CLIENT.GetPackageListV2(getPackageListV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetReportByTaskID(t *testing.T) {
	getReportByTaskIDRequest := &GetReportByTaskIDRequest{
		ClusterID: util.PtrString(""),
		TaskID:    util.PtrString(""),
	}
	result := &GetReportByTaskIDResponse{}
	result, err := CCE_CLIENT.GetReportByTaskID(getReportByTaskIDRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetReportConfig(t *testing.T) {
	getReportConfigRequest := &GetReportConfigRequest{
		ClusterID: util.PtrString(""),
	}
	result := &GetReportConfigResponse{}
	result, err := CCE_CLIENT.GetReportConfig(getReportConfigRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetReportList(t *testing.T) {
	getReportListRequest := &GetReportListRequest{
		ClusterID:        util.PtrString(""),
		PageNo:           util.PtrInt32(int32(0)),
		PageSize:         util.PtrInt32(int32(0)),
		Order:            util.PtrString(""),
		OrderBy:          util.PtrString(""),
		InspectionType:   util.PtrString(""),
		InspectionStatus: util.PtrString(""),
	}
	result := &GetReportListResponse{}
	result, err := CCE_CLIENT.GetReportList(getReportListRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetTaskListV2(t *testing.T) {
	getTaskListV2Request := &GetTaskListV2Request{
		TaskType:      util.PtrString(""),
		TargetID:      util.PtrString(""),
		OperationType: util.PtrString(""),
		Phase:         util.PtrString(""),
		Order:         util.PtrString(""),
		OrderBy:       util.PtrString(""),
		PageNo:        util.PtrInt32(int32(0)),
		PageSize:      util.PtrInt32(int32(0)),
	}
	result := &GetTaskListV2Response{}
	result, err := CCE_CLIENT.GetTaskListV2(getTaskListV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetTheListOfClusterNodeGroupsV2(t *testing.T) {
	getTheListOfClusterNodeGroupsV2Request := &GetTheListOfClusterNodeGroupsV2Request{
		ClusterID:         util.PtrString(""),
		PageNo:            util.PtrInt32(int32(0)),
		PageSize:          util.PtrInt32(int32(0)),
		KeywordType:       util.PtrString(""),
		Keyword:           util.PtrString(""),
		AutoscalerEnabled: util.PtrString(""),
		ChargingType:      util.PtrString(""),
	}
	result := &GetTheListOfClusterNodeGroupsV2Response{}
	result, err := CCE_CLIENT.GetTheListOfClusterNodeGroupsV2(getTheListOfClusterNodeGroupsV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetTheListOfClusterNodesV2(t *testing.T) {
	getTheListOfClusterNodesV2Request := &GetTheListOfClusterNodesV2Request{
		ClusterID:   util.PtrString(""),
		KeywordType: util.PtrString(""),
		Keyword:     util.PtrString(""),
		OrderBy:     util.PtrString(""),
		Order:       util.PtrString(""),
		PageNo:      util.PtrInt32(int32(0)),
		PageSize:    util.PtrInt32(int32(0)),
	}
	result := &GetTheListOfClusterNodesV2Response{}
	result, err := CCE_CLIENT.GetTheListOfClusterNodesV2(getTheListOfClusterNodesV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_HasInspectingTask(t *testing.T) {
	hasInspectingTaskRequest := &HasInspectingTaskRequest{
		ClusterID: util.PtrString(""),
	}
	err := CCE_CLIENT.HasInspectingTask(hasInspectingTaskRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_InstallAddon(t *testing.T) {
	installAddonRequest := &InstallAddonRequest{
		ClusterID: util.PtrString(""),
		Name:      util.PtrString(""),
		Params:    util.PtrString(""),
		Version:   util.PtrString(""),
	}
	result := &InstallAddonResponse{}
	result, err := CCE_CLIENT.InstallAddon(installAddonRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListClusters(t *testing.T) {
	listClustersRequest := &ListClustersRequest{
		KeywordType: util.PtrString(""),
		Keyword:     util.PtrString(""),
		OrderBy:     util.PtrString(""),
		Order:       util.PtrString(""),
		PageNo:      util.PtrInt32(int32(0)),
		PageSize:    util.PtrInt32(int32(0)),
	}
	result := &ListClustersResponse{}
	result, err := CCE_CLIENT.ListClusters(listClustersRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ListDiagnosisReports(t *testing.T) {
	listDiagnosisReportsRequest := &ListDiagnosisReportsRequest{
		ClusterID:    util.PtrString(""),
		Type:         util.PtrString(""),
		PageNo:       util.PtrInt32(int32(0)),
		PageSize:     util.PtrInt32(int32(0)),
		Order:        util.PtrString(""),
		OrderBy:      util.PtrString(""),
		ResultFilter: util.PtrString(""),
	}
	result := &ListDiagnosisReportsResponse{}
	result, err := CCE_CLIENT.ListDiagnosisReports(listDiagnosisReportsRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyIGAutoScaler(t *testing.T) {
	modifyIGAutoScalerRequest := &ModifyIGAutoScalerRequest{
		ClusterID:            util.PtrString(""),
		InstanceGroupID:      util.PtrString(""),
		Enabled:              util.PtrBool(false),
		MinReplicas:          util.PtrInt32(int32(0)),
		MaxReplicas:          util.PtrInt32(int32(0)),
		ScalingGroupPriority: util.PtrInt32(int32(0)),
	}
	result := &ModifyIGAutoScalerResponse{}
	result, err := CCE_CLIENT.ModifyIGAutoScaler(modifyIGAutoScalerRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyNodeGroupNodeShrinkProtectionStatusV2(t *testing.T) {
	modifyNodeGroupNodeShrinkProtectionStatusV2Request := &ModifyNodeGroupNodeShrinkProtectionStatusV2Request{
		ClusterID:         util.PtrString(""),
		InstanceIDs:       []*string{},
		ScaleDownDisabled: util.PtrBool(false),
	}
	result := &ModifyNodeGroupNodeShrinkProtectionStatusV2Response{}
	result, err := CCE_CLIENT.ModifyNodeGroupNodeShrinkProtectionStatusV2(modifyNodeGroupNodeShrinkProtectionStatusV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyTheNumberOfNodeReplicasInANodeGroupV2(t *testing.T) {
	DeleteOption := &DeleteOption{
		DeleteResource:      util.PtrBool(false),
		DeleteCDSSnapshot:   util.PtrBool(false),
		MoveOut:             util.PtrBool(false),
		DrainNode:           util.PtrBool(false),
		Rebuild:             util.PtrBool(false),
		BatchRefundResource: util.PtrBool(false),
	}
	modifyTheNumberOfNodeReplicasInANodeGroupV2Request := &ModifyTheNumberOfNodeReplicasInANodeGroupV2Request{
		ClusterID:       util.PtrString(""),
		InstanceGroupID: util.PtrString(""),
		Replicas:        util.PtrInt32(int32(0)),
		InstanceIDs:     []*string{},
		DeleteInstance:  util.PtrBool(false),
		DeleteOption:    DeleteOption,
	}
	result := &ModifyTheNumberOfNodeReplicasInANodeGroupV2Response{}
	result, err := CCE_CLIENT.ModifyTheNumberOfNodeReplicasInANodeGroupV2(modifyTheNumberOfNodeReplicasInANodeGroupV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_MoveIntoAnExistingNodeV2(t *testing.T) {
	moveIntoAnExistingNodeV2Request := &MoveIntoAnExistingNodeV2Request{
		ClusterID:                          util.PtrString(""),
		InstanceGroupID:                    util.PtrString(""),
		InCluster:                          util.PtrBool(false),
		UseInstanceGroupConfig:             util.PtrBool(false),
		UseInstanceGroupConfigWithDiskInfo: util.PtrBool(false),
		InstallGpuDriver:                   util.PtrBool(false),
		ExistedInstances:                   []*InstanceSet{},
		ExistedInstancesInCluster:          []*ExistedInstanceInCluster{},
	}
	result := &MoveIntoAnExistingNodeV2Response{}
	result, err := CCE_CLIENT.MoveIntoAnExistingNodeV2(moveIntoAnExistingNodeV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_QueryTheConfigurationOfAutoscalerV2(t *testing.T) {
	queryTheConfigurationOfAutoscalerV2Request := &QueryTheConfigurationOfAutoscalerV2Request{
		ClusterID: util.PtrString(""),
	}
	result := &QueryTheConfigurationOfAutoscalerV2Response{}
	result, err := CCE_CLIENT.QueryTheConfigurationOfAutoscalerV2(queryTheConfigurationOfAutoscalerV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RecommendClusterIPCIDR(t *testing.T) {
	recommendClusterIPCIDRRequest := &RecommendClusterIPCIDRRequest{
		ClusterMaxServiceNum: util.PtrInt32(int32(0)),
		IpVersion:            util.PtrString(""),
		ContainerCIDR:        util.PtrString(""),
		ContainerCIDRIPv6:    util.PtrString(""),
		PrivateNetCIDRs:      []*string{},
		PrivateNetCIDRIPv6s:  []*string{},
		VpcID:                util.PtrString(""),
		VpcCIDR:              util.PtrString(""),
		VpcCIDRIPv6:          util.PtrString(""),
	}
	result := &RecommendClusterIPCIDRResponse{}
	result, err := CCE_CLIENT.RecommendClusterIPCIDR(recommendClusterIPCIDRRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RecommendContainerCIDR(t *testing.T) {
	recommendContainerCIDRRequest := &RecommendContainerCIDRRequest{
		ClusterMaxNodeNum:   util.PtrInt32(int32(0)),
		IpVersion:           util.PtrString(""),
		K8sVersion:          util.PtrString(""),
		MaxPodsPerNode:      util.PtrInt32(int32(0)),
		PrivateNetCIDRs:     []*string{},
		PrivateNetCIDRIPv6s: []*string{},
		VpcID:               util.PtrString(""),
		VpcCIDR:             util.PtrString(""),
		VpcCIDRIPv6:         util.PtrString(""),
	}
	result := &RecommendContainerCIDRResponse{}
	result, err := CCE_CLIENT.RecommendContainerCIDR(recommendContainerCIDRRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RetrieveTheNodeGroupNodeListV2(t *testing.T) {
	retrieveTheNodeGroupNodeListV2Request := &RetrieveTheNodeGroupNodeListV2Request{
		ClusterID:       util.PtrString(""),
		InstanceGroupID: util.PtrString(""),
		PageNo:          util.PtrInt32(int32(0)),
		PageSize:        util.PtrInt32(int32(0)),
	}
	result := &RetrieveTheNodeGroupNodeListV2Response{}
	result, err := CCE_CLIENT.RetrieveTheNodeGroupNodeListV2(retrieveTheNodeGroupNodeListV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_StepsToObtainNodeEventsV2(t *testing.T) {
	stepsToObtainNodeEventsV2Request := &StepsToObtainNodeEventsV2Request{
		InstanceID: util.PtrString(""),
	}
	result := &StepsToObtainNodeEventsV2Response{}
	result, err := CCE_CLIENT.StepsToObtainNodeEventsV2(stepsToObtainNodeEventsV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_SynchronizeNodeMetadataV2(t *testing.T) {
	synchronizeNodeMetadataV2Request := &SynchronizeNodeMetadataV2Request{
		ClusterID: util.PtrString(""),
	}
	result := &SynchronizeNodeMetadataV2Response{}
	result, err := CCE_CLIENT.SynchronizeNodeMetadataV2(synchronizeNodeMetadataV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UnInstallAddon(t *testing.T) {
	unInstallAddonRequest := &UnInstallAddonRequest{
		ClusterID:    util.PtrString(""),
		Name:         util.PtrString(""),
		InstanceName: util.PtrString(""),
	}
	result := &UnInstallAddonResponse{}
	result, err := CCE_CLIENT.UnInstallAddon(unInstallAddonRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateAddon(t *testing.T) {
	updateAddonRequest := &UpdateAddonRequest{
		ClusterID:    util.PtrString(""),
		Name:         util.PtrString(""),
		InstanceName: util.PtrString(""),
		Params:       util.PtrString(""),
	}
	result := &UpdateAddonResponse{}
	result, err := CCE_CLIENT.UpdateAddon(updateAddonRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateAutoscalerConfigurationV2(t *testing.T) {
	CustomConfigs := make(map[string]string)
	updateAutoscalerConfigurationV2Request := &UpdateAutoscalerConfigurationV2Request{
		ClusterID:                        util.PtrString(""),
		Expander:                         util.PtrString(""),
		InstanceGroups:                   []*map[string]interface{}{},
		KubeVersion:                      util.PtrString(""),
		MaxEmptyBulkDelete:               util.PtrInt32(int32(0)),
		ScaleDownDelayAfterAdd:           util.PtrInt32(int32(0)),
		ScaleDownEnabled:                 util.PtrBool(false),
		ScaleDownGPUUtilizationThreshold: util.PtrInt32(int32(0)),
		ScaleDownUnneededTime:            util.PtrInt32(int32(0)),
		ScaleDownUtilizationThreshold:    util.PtrInt32(int32(0)),
		SkipNodesWithLocalStorage:        util.PtrBool(false),
		SkipNodesWithSystemPods:          util.PtrBool(false),
		CustomConfigs:                    &CustomConfigs,
	}
	result := &UpdateAutoscalerConfigurationV2Response{}
	result, err := CCE_CLIENT.UpdateAutoscalerConfigurationV2(updateAutoscalerConfigurationV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateClusterCert(t *testing.T) {
	ConfigureAPIServerCertSAN := &ConfigureAPIServerCertSAN{
		ClusterID:        util.PtrString(""),
		ApiServerCertSAN: []*string{},
	}
	updateClusterCertRequest := &UpdateClusterCertRequest{
		ClusterID:                 util.PtrString(""),
		ConfigureAPIServerCertSAN: ConfigureAPIServerCertSAN,
	}
	result := &UpdateClusterCertResponse{}
	result, err := CCE_CLIENT.UpdateClusterCert(updateClusterCertRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateClusterDeleteProtec(t *testing.T) {
	updateClusterDeleteProtecRequest := &UpdateClusterDeleteProtecRequest{
		ClusterID:    util.PtrString(""),
		ForbidDelete: util.PtrBool(false),
	}
	result := &UpdateClusterDeleteProtecResponse{}
	result, err := CCE_CLIENT.UpdateClusterDeleteProtec(updateClusterDeleteProtecRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateClusterDiskEncryp(t *testing.T) {
	ConfigureKMSEncryption := &ConfigureKMSEncryption{
		Action:   util.PtrString(""),
		KmsKeyID: util.PtrString(""),
	}
	updateClusterDiskEncrypRequest := &UpdateClusterDiskEncrypRequest{
		ClusterID:              util.PtrString(""),
		ConfigureKMSEncryption: ConfigureKMSEncryption,
	}
	result := &UpdateClusterDiskEncrypResponse{}
	result, err := CCE_CLIENT.UpdateClusterDiskEncryp(updateClusterDiskEncrypRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateInspectionItems(t *testing.T) {
	updateInspectionItemsRequest := &UpdateInspectionItemsRequest{
		ClusterID: util.PtrString(""),
	}
	err := CCE_CLIENT.UpdateInspectionItems(updateInspectionItemsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateInspectionSubscriptionConfig(t *testing.T) {
	InspectionConfig := &InspectionConfig{
		IsInspectionEnabled: util.PtrBool(false),
		InspectionFrequency: util.PtrString(""),
	}
	SubscriptionConfig := &SubscriptionConfig{
		IsSubscriptionEnabled: util.PtrBool(false),
		SubscriptionFrequency: util.PtrString(""),
		ReceiveMethod:         [][]string{},
	}
	updateInspectionSubscriptionConfigRequest := &UpdateInspectionSubscriptionConfigRequest{
		ClusterID:          util.PtrString(""),
		InspectionConfig:   InspectionConfig,
		SubscriptionConfig: SubscriptionConfig,
	}
	err := CCE_CLIENT.UpdateInspectionSubscriptionConfig(updateInspectionSubscriptionConfigRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateNodeAttributesV2(t *testing.T) {
	Labels := make(map[string]string)
	Annotations := make(map[string]string)
	updateNodeAttributesV2Request := &UpdateNodeAttributesV2Request{
		ClusterID:           util.PtrString(""),
		InstanceID:          util.PtrString(""),
		Labels:              &Labels,
		Annotations:         &Annotations,
		Taints:              []*Taint{},
		CceInstancePriority: util.PtrInt32(int32(0)),
	}
	result := &UpdateNodeAttributesV2Response{}
	result, err := CCE_CLIENT.UpdateNodeAttributesV2(updateNodeAttributesV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpgradeAddon(t *testing.T) {
	upgradeAddonRequest := &UpgradeAddonRequest{
		ClusterID:     util.PtrString(""),
		Name:          util.PtrString(""),
		TargetVersion: util.PtrString(""),
		InstanceName:  util.PtrString(""),
		Params:        util.PtrString(""),
	}
	result := &UpgradeAddonResponse{}
	result, err := CCE_CLIENT.UpgradeAddon(upgradeAddonRequest)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ViewTaskDetailsV2(t *testing.T) {
	viewTaskDetailsV2Request := &ViewTaskDetailsV2Request{
		TaskType: util.PtrString(""),
		TaskID:   util.PtrString(""),
	}
	result := &ViewTaskDetailsV2Response{}
	result, err := CCE_CLIENT.ViewTaskDetailsV2(viewTaskDetailsV2Request)
	if err != nil {
		fmt.Println("request failed:", err)
		return
	}
	data, err := json.MarshalIndent(result, "", "    ")
	if err != nil {
		fmt.Println("json marshalIndent failed:", err)
		return
	}
	fmt.Println(string(data))
	ExpectEqual(t.Errorf, nil, err)
}
