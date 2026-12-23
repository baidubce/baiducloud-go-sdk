package rabbitmq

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
	RABBITMQ_CLIENT *Client
)

// For security reason, ak/sk should not hard write here.
type Conf struct {
	AK        string
	SK        string
	Endpoint  string
	ApiKey    string
	SecretKey string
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
	// RABBITMQ_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

	// ==== AccessToken 鉴权（API Key / Secret Key 换取 AccessToken）====
	// RABBITMQ_CLIENT, _ = NewClientWithAccessToken(confObj.ApiKey, confObj.SecretKey, confObj.Endpoint)

	// ==== API Key 鉴权 ====
	RABBITMQ_CLIENT, _ = NewClientWithApiKey(confObj.ApiKey, confObj.Endpoint)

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

func TestClient_CreateCluster(t *testing.T) {
	Provisioned := &Provisioned{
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
		Billing: &Billing{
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
	createClusterRequest := &CreateClusterRequest{
		Name:         util.PtrString(""),
		Description:  util.PtrString(""),
		Mode:         util.PtrString(""),
		RabbitmqType: util.PtrString(""),
		Provisioned:  Provisioned,
		Tags:         []*Tag{},
	}
	result := &CreateClusterResponse{}
	result, err := RABBITMQ_CLIENT.CreateCluster(createClusterRequest)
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
		ClusterId: util.PtrString(""),
	}
	result := &DeleteClusterResponse{}
	result, err := RABBITMQ_CLIENT.DeleteCluster(deleteClusterRequest)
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
func TestClient_ExpandBrokerDiskCapacity(t *testing.T) {
	expandBrokerDiskCapacityRequest := &ExpandBrokerDiskCapacityRequest{
		ClusterId:   util.PtrString(""),
		StorageSize: util.PtrInt32(int32(0)),
		CouponIds:   []*string{},
		IsAutoPay:   util.PtrBool(false),
	}
	result := &ExpandBrokerDiskCapacityResponse{}
	result, err := RABBITMQ_CLIENT.ExpandBrokerDiskCapacity(expandBrokerDiskCapacityRequest)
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
func TestClient_GetAction(t *testing.T) {
	getActionRequest := &GetActionRequest{
		ClusterId: util.PtrString(""),
		ActionId:  util.PtrString(""),
	}
	result := &GetActionResponse{}
	result, err := RABBITMQ_CLIENT.GetAction(getActionRequest)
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
func TestClient_GetClusterAccessEndpoints(t *testing.T) {
	getClusterAccessEndpointsRequest := &GetClusterAccessEndpointsRequest{
		ClusterId: util.PtrString(""),
	}
	result := &GetClusterAccessEndpointsResponse{}
	result, err := RABBITMQ_CLIENT.GetClusterAccessEndpoints(getClusterAccessEndpointsRequest)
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
func TestClient_GetClusterDetail(t *testing.T) {
	getClusterDetailRequest := &GetClusterDetailRequest{
		ClusterId: util.PtrString(""),
	}
	result := &GetClusterDetailResponse{}
	result, err := RABBITMQ_CLIENT.GetClusterDetail(getClusterDetailRequest)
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
func TestClient_GetClusterNodes(t *testing.T) {
	getClusterNodesRequest := &GetClusterNodesRequest{
		ClusterId: util.PtrString(""),
		Marker:    util.PtrString(""),
		MaxKeys:   util.PtrInt32(int32(0)),
		State:     util.PtrString(""),
	}
	result := &GetClusterNodesResponse{}
	result, err := RABBITMQ_CLIENT.GetClusterNodes(getClusterNodesRequest)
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
func TestClient_GetOperation(t *testing.T) {
	getOperationRequest := &GetOperationRequest{
		ClusterId:   util.PtrString(""),
		ActionId:    util.PtrString(""),
		OperationId: util.PtrString(""),
	}
	result := &GetOperationResponse{}
	result, err := RABBITMQ_CLIENT.GetOperation(getOperationRequest)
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
func TestClient_IncreaseBrokerCount(t *testing.T) {
	increaseBrokerCountRequest := &IncreaseBrokerCountRequest{
		ClusterId:           util.PtrString(""),
		NumberOfBrokerNodes: util.PtrInt32(int32(0)),
		CouponIds:           []*string{},
		IsAutoPay:           util.PtrBool(false),
	}
	result := &IncreaseBrokerCountResponse{}
	result, err := RABBITMQ_CLIENT.IncreaseBrokerCount(increaseBrokerCountRequest)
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
func TestClient_ListActions(t *testing.T) {
	listActionsRequest := &ListActionsRequest{
		ClusterId: util.PtrString(""),
		Marker:    util.PtrString(""),
		MaxKeys:   util.PtrInt32(int32(0)),
		Name:      util.PtrString(""),
	}
	result := &ListActionsResponse{}
	result, err := RABBITMQ_CLIENT.ListActions(listActionsRequest)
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
		Marker:          util.PtrString(""),
		MaxKeys:         util.PtrInt32(int32(0)),
		ClusterName:     util.PtrString(""),
		State:           util.PtrString(""),
		Mode:            util.PtrString(""),
		RabbitmqVersion: util.PtrString(""),
		Payment:         util.PtrString(""),
		TagKey:          util.PtrString(""),
		TagValue:        util.PtrString(""),
	}
	result := &ListClustersResponse{}
	result, err := RABBITMQ_CLIENT.ListClusters(listClustersRequest)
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
func TestClient_StartCluster(t *testing.T) {
	startClusterRequest := &StartClusterRequest{
		ClusterId: util.PtrString(""),
	}
	result := &StartClusterResponse{}
	result, err := RABBITMQ_CLIENT.StartCluster(startClusterRequest)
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
func TestClient_StopCluster(t *testing.T) {
	stopClusterRequest := &StopClusterRequest{
		ClusterId: util.PtrString(""),
	}
	result := &StopClusterResponse{}
	result, err := RABBITMQ_CLIENT.StopCluster(stopClusterRequest)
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
func TestClient_SwitchClusterPublicAccess(t *testing.T) {
	switchClusterPublicAccessRequest := &SwitchClusterPublicAccessRequest{
		ClusterId:           util.PtrString(""),
		PublicAccessEnabled: util.PtrBool(false),
	}
	result := &SwitchClusterPublicAccessResponse{}
	result, err := RABBITMQ_CLIENT.SwitchClusterPublicAccess(switchClusterPublicAccessRequest)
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
func TestClient_UpdateBrokerNodeType(t *testing.T) {
	updateBrokerNodeTypeRequest := &UpdateBrokerNodeTypeRequest{
		ClusterId: util.PtrString(""),
		NodeType:  util.PtrString(""),
		CouponIds: []*string{},
		IsAutoPay: util.PtrBool(false),
	}
	result := &UpdateBrokerNodeTypeResponse{}
	result, err := RABBITMQ_CLIENT.UpdateBrokerNodeType(updateBrokerNodeTypeRequest)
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
func TestClient_UpdateSecurityGroups(t *testing.T) {
	updateSecurityGroupsRequest := &UpdateSecurityGroupsRequest{
		ClusterId:        util.PtrString(""),
		SecurityGroupIds: []*string{},
	}
	result := &UpdateSecurityGroupsResponse{}
	result, err := RABBITMQ_CLIENT.UpdateSecurityGroups(updateSecurityGroupsRequest)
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
