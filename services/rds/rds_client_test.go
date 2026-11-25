package rds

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
	RDS_CLIENT *Client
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
	RDS_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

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

func TestClient_AddAccountApiAtTableGranularity(t *testing.T) {
	Privilege := &TableLevelPrivilegeRequest{
		RdsType:   util.PtrString(""),
		Globals:   []*string{},
		Databases: []*TableLevelDbPrivilege{},
		Tables:    []*TableLevelTbPrivilege{},
		Proxys:    []*ProxyWrFlagInfo{},
	}
	addAccountApiAtTableGranularityRequest := &AddAccountApiAtTableGranularityRequest{
		InstanceId:    util.PtrString(""),
		User:          util.PtrString(""),
		Host:          util.PtrString(""),
		Password:      util.PtrString(""),
		RdsType:       util.PtrString(""),
		SuperUserFlag: util.PtrString(""),
		Remark:        util.PtrString(""),
		Privilege:     Privilege,
	}
	err := RDS_CLIENT.AddAccountApiAtTableGranularity(addAccountApiAtTableGranularityRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_BatchConfigurationOfInstances(t *testing.T) {
	batchConfigurationOfInstancesRequest := &BatchConfigurationOfInstancesRequest{
		InstanceId:     util.PtrString(""),
		CpuCount:       util.PtrInt32(int32(0)),
		MemoryCapacity: util.PtrInt32(int32(0)),
		VolumeCapacity: util.PtrInt32(int32(0)),
		ReadReplicas:   []*ReplicaRequest{},
		IsBatchResize:  util.PtrBool(false),
		IsDirectPay:    util.PtrBool(false),
		IsEnhanced:     util.PtrBool(false),
		EffectiveTime:  util.PtrString(""),
		MasterAzone:    util.PtrString(""),
		BackupAzone:    util.PtrString(""),
		DiskIoType:     util.PtrString(""),
		SubnetId:       util.PtrString(""),
		EdgeSubnetId:   util.PtrString(""),
		Subnets:        []*SubnetMap{},
		CouponId:       []*int64{},
	}
	result := &BatchConfigurationOfInstancesResponse{}
	result, err := RDS_CLIENT.BatchConfigurationOfInstances(batchConfigurationOfInstancesRequest)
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
func TestClient_BatchJoinTheHotActiveInstanceGroup(t *testing.T) {
	batchJoinTheHotActiveInstanceGroupRequest := &BatchJoinTheHotActiveInstanceGroupRequest{
		LeaderId:    util.PtrString(""),
		FollowerIds: []*string{},
		Name:        util.PtrString(""),
	}
	err := RDS_CLIENT.BatchJoinTheHotActiveInstanceGroup(batchJoinTheHotActiveInstanceGroupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_BindingTags(t *testing.T) {
	bindingTagsRequest := &BindingTagsRequest{
		Resources: []*Resource{},
	}
	err := RDS_CLIENT.BindingTags(bindingTagsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeAccountPassword(t *testing.T) {
	changeAccountPasswordRequest := &ChangeAccountPasswordRequest{
		InstanceId:  util.PtrString(""),
		AccountName: util.PtrString(""),
		Password:    util.PtrString(""),
	}
	err := RDS_CLIENT.ChangeAccountPassword(changeAccountPasswordRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeOfMainRole(t *testing.T) {
	changeOfMainRoleRequest := &ChangeOfMainRoleRequest{
		GroupId:  util.PtrString(""),
		LeaderId: util.PtrString(""),
	}
	err := RDS_CLIENT.ChangeOfMainRole(changeOfMainRoleRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeTheNameOfTheHotActiveInstanceGroup(t *testing.T) {
	changeTheNameOfTheHotActiveInstanceGroupRequest := &ChangeTheNameOfTheHotActiveInstanceGroupRequest{
		GroupId: util.PtrString(""),
		Name:    util.PtrString(""),
	}
	err := RDS_CLIENT.ChangeTheNameOfTheHotActiveInstanceGroup(changeTheNameOfTheHotActiveInstanceGroupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CheckTheWhitelist(t *testing.T) {
	checkTheWhitelistRequest := &CheckTheWhitelistRequest{
		InstanceId: util.PtrString(""),
	}
	result := &CheckTheWhitelistResponse{}
	result, err := RDS_CLIENT.CheckTheWhitelist(checkTheWhitelistRequest)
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
func TestClient_ClusterStatusCheck(t *testing.T) {
	clusterStatusCheckRequest := &ClusterStatusCheckRequest{
		InstanceId: util.PtrString(""),
	}
	result := &ClusterStatusCheckResponse{}
	result, err := RDS_CLIENT.ClusterStatusCheck(clusterStatusCheckRequest)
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
func TestClient_CopyParameterTemplate(t *testing.T) {
	copyParameterTemplateRequest := &CopyParameterTemplateRequest{
		Name:       util.PtrString(""),
		Desc:       util.PtrString(""),
		TemplateId: util.PtrString(""),
	}
	err := RDS_CLIENT.CopyParameterTemplate(copyParameterTemplateRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateADatabase(t *testing.T) {
	createADatabaseRequest := &CreateADatabaseRequest{
		InstanceId:        util.PtrString(""),
		CharacterSetName:  util.PtrString(""),
		DbName:            util.PtrString(""),
		Remark:            util.PtrString(""),
		AccountPrivileges: []*AccountPrivilege{},
		Ctype:             util.PtrString(""),
		Collate:           util.PtrString(""),
		Owner:             util.PtrString(""),
	}
	err := RDS_CLIENT.CreateADatabase(createADatabaseRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateAPrimaryInstance(t *testing.T) {
	Billing := &Billing{
		PaymentTiming: util.PtrString(""),
		Reservation: &Reservation{
			ReservationLength:   util.PtrInt32(int32(0)),
			ReservationTimeUnit: util.PtrString(""),
		},
	}
	InitialDataReference := &InitialDataReference{
		InstanceId:    util.PtrString(""),
		ReferenceType: util.PtrString(""),
		Datetime:      util.PtrString(""),
		SnapshotId:    util.PtrString(""),
	}
	createAPrimaryInstanceRequest := &CreateAPrimaryInstanceRequest{
		ClientToken:          util.PtrString(""),
		Billing:              Billing,
		PurchaseCount:        util.PtrInt32(int32(0)),
		InstanceName:         util.PtrString(""),
		Engine:               util.PtrString(""),
		EngineVersion:        util.PtrString(""),
		Category:             util.PtrString(""),
		CpuCount:             util.PtrInt32(int32(0)),
		MemoryCapacity:       util.PtrInt32(int32(0)),
		VolumeCapacity:       util.PtrInt32(int32(0)),
		DiskIoType:           util.PtrString(""),
		ZoneNames:            []*string{},
		BcmGroupName:         util.PtrString(""),
		VpcId:                util.PtrString(""),
		IsDirectPay:          util.PtrBool(false),
		Subnets:              []*SubnetMap{},
		Tags:                 []*Tag{},
		BgwGroupId:           util.PtrString(""),
		BgwGroupExclusive:    util.PtrBool(false),
		CharacterSetName:     util.PtrString(""),
		AutoRenewTimeUnit:    util.PtrString(""),
		AutoRenewTime:        util.PtrInt32(int32(0)),
		LowerCaseTableNames:  util.PtrInt32(int32(0)),
		ParameterTemplateId:  util.PtrString(""),
		Ovip:                 util.PtrString(""),
		EntryPort:            util.PtrInt32(int32(0)),
		ReplicationType:      util.PtrString(""),
		ResourceGroupId:      util.PtrString(""),
		InitialDataReference: InitialDataReference,
		Data:                 []*RecoveryToSourceInstanceModel{},
		LeaderInstanceId:     util.PtrString(""),
		ResourceType:         util.PtrString(""),
	}
	result := &CreateAPrimaryInstanceResponse{}
	result, err := RDS_CLIENT.CreateAPrimaryInstance(createAPrimaryInstanceRequest)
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
func TestClient_CreateAProxyInstance(t *testing.T) {
	Billing := &Billing{
		PaymentTiming: util.PtrString(""),
		Reservation: &Reservation{
			ReservationLength:   util.PtrInt32(int32(0)),
			ReservationTimeUnit: util.PtrString(""),
		},
	}
	createAProxyInstanceRequest := &CreateAProxyInstanceRequest{
		ClientToken:      util.PtrString(""),
		Billing:          Billing,
		SourceInstanceId: util.PtrString(""),
		InstanceName:     util.PtrString(""),
		NodeAmount:       util.PtrInt32(int32(0)),
		ZoneNames:        []*string{},
		VpcId:            util.PtrString(""),
		IsDirectPay:      util.PtrBool(false),
		Subnets:          []*SubnetMap{},
		Ovip:             util.PtrString(""),
		EntryPort:        util.PtrInt32(int32(0)),
		ResourceGroupId:  util.PtrString(""),
	}
	result := &CreateAProxyInstanceResponse{}
	result, err := RDS_CLIENT.CreateAProxyInstance(createAProxyInstanceRequest)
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
func TestClient_CreateAccount(t *testing.T) {
	createAccountRequest := &CreateAccountRequest{
		InstanceId:         util.PtrString(""),
		AccountName:        util.PtrString(""),
		Password:           util.PtrString(""),
		AccountType:        util.PtrString(""),
		DatabasePrivileges: []*DatabasePrivilege{},
		Desc:               util.PtrString(""),
		RdsType:            util.PtrString(""),
	}
	err := RDS_CLIENT.CreateAccount(createAccountRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateInstanceGroup(t *testing.T) {
	createInstanceGroupRequest := &CreateInstanceGroupRequest{
		Name:     util.PtrString(""),
		LeaderId: util.PtrString(""),
	}
	result := &CreateInstanceGroupResponse{}
	result, err := RDS_CLIENT.CreateInstanceGroup(createInstanceGroupRequest)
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
func TestClient_CreateReadOnlyGroup(t *testing.T) {
	createReadOnlyGroupRequest := &CreateReadOnlyGroupRequest{
		SourceAppId:       util.PtrString(""),
		VpcId:             util.PtrString(""),
		SubnetId:          util.PtrString(""),
		RoGroupName:       util.PtrString(""),
		EnableDelayOff:    util.PtrBool(false),
		LeastAppAmount:    util.PtrInt32(int32(0)),
		BalanceReload:     util.PtrBool(false),
		BgwGroupExclusive: util.PtrBool(false),
		BgwGroupId:        util.PtrString(""),
		EntryPort:         util.PtrInt32(int32(0)),
		VnetIp:            util.PtrString(""),
		DelayThreshold:    util.PtrInt32(int32(0)),
	}
	result := &CreateReadOnlyGroupResponse{}
	result, err := RDS_CLIENT.CreateReadOnlyGroup(createReadOnlyGroupRequest)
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
func TestClient_CreateReadOnlyInstance(t *testing.T) {
	Billing := &Billing{
		PaymentTiming: util.PtrString(""),
		Reservation: &Reservation{
			ReservationLength:   util.PtrInt32(int32(0)),
			ReservationTimeUnit: util.PtrString(""),
		},
	}
	createReadOnlyInstanceRequest := &CreateReadOnlyInstanceRequest{
		ClientToken:           util.PtrString(""),
		Billing:               Billing,
		SourceInstanceId:      util.PtrString(""),
		InstanceName:          util.PtrString(""),
		CpuCount:              util.PtrInt32(int32(0)),
		MemoryCapacity:        util.PtrInt32(int32(0)),
		VolumeCapacity:        util.PtrInt32(int32(0)),
		DiskIoType:            util.PtrString(""),
		ZoneNames:             []*string{},
		VpcId:                 util.PtrString(""),
		BcmGroupName:          util.PtrString(""),
		IsDirectPay:           util.PtrBool(false),
		Subnets:               []*SubnetMap{},
		Ovip:                  util.PtrString(""),
		EntryPort:             util.PtrInt32(int32(0)),
		ResourceGroupId:       util.PtrString(""),
		ReplicaType:           util.PtrString(""),
		IsInheritMasterAuthip: util.PtrBool(false),
		PurchaseCount:         util.PtrInt32(int32(0)),
		ResourceType:          util.PtrString(""),
		AutoRenewTimeUnit:     util.PtrString(""),
		AutoRenewTime:         util.PtrInt32(int32(0)),
	}
	result := &CreateReadOnlyInstanceResponse{}
	result, err := RDS_CLIENT.CreateReadOnlyInstance(createReadOnlyInstanceRequest)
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
func TestClient_DeleteASingleInstance(t *testing.T) {
	deleteASingleInstanceRequest := &DeleteASingleInstanceRequest{
		InstanceId: util.PtrString(""),
	}
	err := RDS_CLIENT.DeleteASingleInstance(deleteASingleInstanceRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteAccount(t *testing.T) {
	deleteAccountRequest := &DeleteAccountRequest{
		InstanceId:  util.PtrString(""),
		AccountName: util.PtrString(""),
	}
	err := RDS_CLIENT.DeleteAccount(deleteAccountRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteHotActiveInstanceGroup(t *testing.T) {
	deleteHotActiveInstanceGroupRequest := &DeleteHotActiveInstanceGroupRequest{
		GroupId: util.PtrString(""),
	}
	err := RDS_CLIENT.DeleteHotActiveInstanceGroup(deleteHotActiveInstanceGroupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteReadOnlyGroup(t *testing.T) {
	deleteReadOnlyGroupRequest := &DeleteReadOnlyGroupRequest{
		SourceAppId: util.PtrString(""),
		RoGroupId:   util.PtrString(""),
	}
	err := RDS_CLIENT.DeleteReadOnlyGroup(deleteReadOnlyGroupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteTheDatabase(t *testing.T) {
	deleteTheDatabaseRequest := &DeleteTheDatabaseRequest{
		InstanceId: util.PtrString(""),
		DbName:     util.PtrString(""),
	}
	err := RDS_CLIENT.DeleteTheDatabase(deleteTheDatabaseRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteTheSpecifiedBackupSet(t *testing.T) {
	deleteTheSpecifiedBackupSetRequest := &DeleteTheSpecifiedBackupSetRequest{
		InstanceId: util.PtrString(""),
		SnapshotId: util.PtrString(""),
	}
	err := RDS_CLIENT.DeleteTheSpecifiedBackupSet(deleteTheSpecifiedBackupSetRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DialTestInterface(t *testing.T) {
	dialTestInterfaceRequest := &DialTestInterfaceRequest{
		InstanceId: util.PtrString(""),
	}
	result := &DialTestInterfaceResponse{}
	result, err := RDS_CLIENT.DialTestInterface(dialTestInterfaceRequest)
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
func TestClient_DoesTheInstanceSupportEnablingAutomaticExpansion(t *testing.T) {
	doesTheInstanceSupportEnablingAutomaticExpansionRequest := &DoesTheInstanceSupportEnablingAutomaticExpansionRequest{
		InstanceId: util.PtrString(""),
	}
	result := &DoesTheInstanceSupportEnablingAutomaticExpansionResponse{}
	result, err := RDS_CLIENT.DoesTheInstanceSupportEnablingAutomaticExpansion(doesTheInstanceSupportEnablingAutomaticExpansionRequest)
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
func TestClient_ErrorLogList(t *testing.T) {
	errorLogListRequest := &ErrorLogListRequest{
		InstanceId: util.PtrString(""),
		Datetime:   util.PtrString(""),
	}
	result := &ErrorLogListResponse{}
	result, err := RDS_CLIENT.ErrorLogList(errorLogListRequest)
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
func TestClient_ExampleGroupList(t *testing.T) {
	exampleGroupListRequest := &ExampleGroupListRequest{
		Manner:           util.PtrString(""),
		Order:            util.PtrString(""),
		OrderBy:          util.PtrString(""),
		PageNo:           util.PtrInt32(int32(0)),
		PageSize:         util.PtrInt32(int32(0)),
		FilterMapStr:     util.PtrString(""),
		DaysToExpiration: util.PtrString(""),
	}
	result := &ExampleGroupListResponse{}
	result, err := RDS_CLIENT.ExampleGroupList(exampleGroupListRequest)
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
func TestClient_ExitTheHotActiveInstanceGroup(t *testing.T) {
	exitTheHotActiveInstanceGroupRequest := &ExitTheHotActiveInstanceGroupRequest{
		GroupId:    util.PtrString(""),
		InstanceId: util.PtrString(""),
	}
	err := RDS_CLIENT.ExitTheHotActiveInstanceGroup(exitTheHotActiveInstanceGroupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ForceSwitchingOfHotActiveInstanceGroups(t *testing.T) {
	forceSwitchingOfHotActiveInstanceGroupsRequest := &ForceSwitchingOfHotActiveInstanceGroupsRequest{
		GroupId:   util.PtrString(""),
		LeaderId:  util.PtrString(""),
		Force:     util.PtrInt32(int32(0)),
		MaxBehind: util.PtrInt32(int32(0)),
	}
	result := &ForceSwitchingOfHotActiveInstanceGroupsResponse{}
	result, err := RDS_CLIENT.ForceSwitchingOfHotActiveInstanceGroups(forceSwitchingOfHotActiveInstanceGroupsRequest)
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
func TestClient_GetInstanceLargeVersionListApi(t *testing.T) {
	getInstanceLargeVersionListApiRequest := &GetInstanceLargeVersionListApiRequest{
		InstanceId: util.PtrString(""),
	}
	result := &GetInstanceLargeVersionListApiResponse{}
	result, err := RDS_CLIENT.GetInstanceLargeVersionListApi(getInstanceLargeVersionListApiRequest)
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
func TestClient_GetOrderStatus(t *testing.T) {
	getOrderStatusRequest := &GetOrderStatusRequest{
		OrderId: util.PtrString(""),
	}
	result := &GetOrderStatusResponse{}
	result, err := RDS_CLIENT.GetOrderStatus(getOrderStatusRequest)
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
func TestClient_GetParameterTemplateDetails(t *testing.T) {
	getParameterTemplateDetailsRequest := &GetParameterTemplateDetailsRequest{
		TemplateId: util.PtrString(""),
	}
	result := &GetParameterTemplateDetailsResponse{}
	result, err := RDS_CLIENT.GetParameterTemplateDetails(getParameterTemplateDetailsRequest)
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
func TestClient_GetParameterTemplateList(t *testing.T) {
	getParameterTemplateListRequest := &GetParameterTemplateListRequest{
		PageNo:    util.PtrInt32(int32(0)),
		PageSize:  util.PtrInt32(int32(0)),
		Type:      util.PtrString(""),
		DbType:    util.PtrString(""),
		DbVersion: util.PtrString(""),
	}
	result := &GetParameterTemplateListResponse{}
	result, err := RDS_CLIENT.GetParameterTemplateList(getParameterTemplateListRequest)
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
func TestClient_GetPgLogDetails(t *testing.T) {
	getPgLogDetailsRequest := &GetPgLogDetailsRequest{
		InstanceId:             util.PtrString(""),
		PglogId:                util.PtrString(""),
		DownloadValidTimeInSec: util.PtrInt32(int32(0)),
	}
	result := &GetPgLogDetailsResponse{}
	result, err := RDS_CLIENT.GetPgLogDetails(getPgLogDetailsRequest)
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
func TestClient_GetPgLogList(t *testing.T) {
	getPgLogListRequest := &GetPgLogListRequest{
		InstanceId: util.PtrString(""),
		Date:       util.PtrString(""),
	}
	result := &GetPgLogListResponse{}
	result, err := RDS_CLIENT.GetPgLogList(getPgLogListRequest)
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
func TestClient_GetSubnetList(t *testing.T) {
	getSubnetListRequest := &GetSubnetListRequest{
		VpcId:    util.PtrString(""),
		ZoneName: util.PtrString(""),
	}
	result := &GetSubnetListResponse{}
	result, err := RDS_CLIENT.GetSubnetList(getSubnetListRequest)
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
func TestClient_GetTheListOfAvailableZones(t *testing.T) {
	result := &GetTheListOfAvailableZonesResponse{}
	result, err := RDS_CLIENT.GetTheListOfAvailableZones()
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
func TestClient_HotActiveInstanceGroupStrongCutting(t *testing.T) {
	hotActiveInstanceGroupStrongCuttingRequest := &HotActiveInstanceGroupStrongCuttingRequest{
		GroupId:   util.PtrString(""),
		LeaderId:  util.PtrString(""),
		Force:     util.PtrInt32(int32(0)),
		MaxBehind: util.PtrInt32(int32(0)),
	}
	result := &HotActiveInstanceGroupStrongCuttingResponse{}
	result, err := RDS_CLIENT.HotActiveInstanceGroupStrongCutting(hotActiveInstanceGroupStrongCuttingRequest)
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
func TestClient_InitiateAMajorVersionUpgradeApi(t *testing.T) {
	initiateAMajorVersionUpgradeApiRequest := &InitiateAMajorVersionUpgradeApiRequest{
		InstanceId:         util.PtrString(""),
		TargetMajorVersion: util.PtrString(""),
		EffectiveTime:      util.PtrString(""),
	}
	err := RDS_CLIENT.InitiateAMajorVersionUpgradeApi(initiateAMajorVersionUpgradeApiRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_InstanceEnablesAutomaticRenewal(t *testing.T) {
	instanceEnablesAutomaticRenewalRequest := &InstanceEnablesAutomaticRenewalRequest{
		InstanceIds:       []*string{},
		AutoRenewTimeUnit: util.PtrString(""),
		AutoRenewTime:     util.PtrInt32(int32(0)),
	}
	err := RDS_CLIENT.InstanceEnablesAutomaticRenewal(instanceEnablesAutomaticRenewalRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_InstanceGroupDetails(t *testing.T) {
	instanceGroupDetailsRequest := &InstanceGroupDetailsRequest{
		GroupId: util.PtrString(""),
	}
	result := &InstanceGroupDetailsResponse{}
	result, err := RDS_CLIENT.InstanceGroupDetails(instanceGroupDetailsRequest)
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
func TestClient_InstanceGroupPreCheckDataCheck(t *testing.T) {
	instanceGroupPreCheckDataCheckRequest := &InstanceGroupPreCheckDataCheckRequest{
		InstanceId: util.PtrString(""),
	}
	result := &InstanceGroupPreCheckDataCheckResponse{}
	result, err := RDS_CLIENT.InstanceGroupPreCheckDataCheck(instanceGroupPreCheckDataCheckRequest)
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
func TestClient_InstanceGroupPreCheckGtidCheck(t *testing.T) {
	instanceGroupPreCheckGtidCheckRequest := &InstanceGroupPreCheckGtidCheckRequest{
		InstanceId: util.PtrString(""),
	}
	result := &InstanceGroupPreCheckGtidCheckResponse{}
	result, err := RDS_CLIENT.InstanceGroupPreCheckGtidCheck(instanceGroupPreCheckGtidCheckRequest)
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
func TestClient_InstanceGroupPreCheckInstanceConnectivityCheck(t *testing.T) {
	instanceGroupPreCheckInstanceConnectivityCheckRequest := &InstanceGroupPreCheckInstanceConnectivityCheckRequest{
		SourceId: util.PtrString(""),
		TargetId: util.PtrString(""),
	}
	result := &InstanceGroupPreCheckInstanceConnectivityCheckResponse{}
	result, err := RDS_CLIENT.InstanceGroupPreCheckInstanceConnectivityCheck(instanceGroupPreCheckInstanceConnectivityCheckRequest)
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
func TestClient_InstanceStartup(t *testing.T) {
	instanceStartupRequest := &InstanceStartupRequest{
		InstanceIds: []*string{},
	}
	err := RDS_CLIENT.InstanceStartup(instanceStartupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_InstanceUpgradeMiniVersion(t *testing.T) {
	instanceUpgradeMiniVersionRequest := &InstanceUpgradeMiniVersionRequest{
		InstanceId:         util.PtrString(""),
		TargetMinorVersion: util.PtrString(""),
		EffectiveTime:      util.PtrString(""),
	}
	err := RDS_CLIENT.InstanceUpgradeMiniVersion(instanceUpgradeMiniVersionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_JoinAnInstanceGroup(t *testing.T) {
	joinAnInstanceGroupRequest := &JoinAnInstanceGroupRequest{
		GroupId:    util.PtrString(""),
		FollowerId: util.PtrString(""),
	}
	result := &JoinAnInstanceGroupResponse{}
	result, err := RDS_CLIENT.JoinAnInstanceGroup(joinAnInstanceGroupRequest)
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
func TestClient_ListAssociatedReadOnlyGroups(t *testing.T) {
	listAssociatedReadOnlyGroupsRequest := &ListAssociatedReadOnlyGroupsRequest{
		SourceAppId: util.PtrString(""),
	}
	result := &ListAssociatedReadOnlyGroupsResponse{}
	result, err := RDS_CLIENT.ListAssociatedReadOnlyGroups(listAssociatedReadOnlyGroupsRequest)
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
func TestClient_ManuallyInitiateFullPhysicalBackup(t *testing.T) {
	manuallyInitiateFullPhysicalBackupRequest := &ManuallyInitiateFullPhysicalBackupRequest{
		InstanceId:     util.PtrString(""),
		EffectiveTime:  util.PtrString(""),
		DataBackupType: util.PtrString(""),
	}
	err := RDS_CLIENT.ManuallyInitiateFullPhysicalBackup(manuallyInitiateFullPhysicalBackupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_MinorVersionPreCheck(t *testing.T) {
	minorVersionPreCheckRequest := &MinorVersionPreCheckRequest{
		LeaderId:   util.PtrString(""),
		FollowerId: util.PtrString(""),
	}
	result := &MinorVersionPreCheckResponse{}
	result, err := RDS_CLIENT.MinorVersionPreCheck(minorVersionPreCheckRequest)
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
func TestClient_ModifyAccountNotes(t *testing.T) {
	modifyAccountNotesRequest := &ModifyAccountNotesRequest{
		InstanceId:  util.PtrString(""),
		AccountName: util.PtrString(""),
		Remark:      util.PtrString(""),
	}
	err := RDS_CLIENT.ModifyAccountNotes(modifyAccountNotesRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyAccountPermissions(t *testing.T) {
	modifyAccountPermissionsRequest := &ModifyAccountPermissionsRequest{
		InstanceId:         util.PtrString(""),
		AccountName:        util.PtrString(""),
		DatabasePrivileges: []*DatabasePrivilege{},
	}
	err := RDS_CLIENT.ModifyAccountPermissions(modifyAccountPermissionsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyBackupStrategy(t *testing.T) {
	modifyBackupStrategyRequest := &ModifyBackupStrategyRequest{
		InstanceId:                    util.PtrString(""),
		BackupDays:                    util.PtrString(""),
		BackupTime:                    util.PtrString(""),
		Persistent:                    util.PtrBool(false),
		ExpireInDays:                  util.PtrInt32(int32(0)),
		LogBackupRetainDays:           util.PtrInt32(int32(0)),
		DataBackupType:                util.PtrString(""),
		IncrementalDataBackupEnable:   util.PtrBool(false),
		IncrementalDataBackupInterval: util.PtrInt32(int32(0)),
		LatestDataBackupRetainDays:    util.PtrInt32(int32(0)),
		RetentionPeriod:               util.PtrInt32(int32(0)),
		TimeUnit:                      util.PtrString(""),
		DataBackupCopyEnable:          util.PtrBool(false),
		DataBackupCopyStoragesRegions: []*string{},
		DataBackupCopyRetainDays:      util.PtrInt32(int32(0)),
	}
	err := RDS_CLIENT.ModifyBackupStrategy(modifyBackupStrategyRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyConfigurationParameters(t *testing.T) {
	modifyConfigurationParametersRequest := &ModifyConfigurationParametersRequest{
		InstanceId:    util.PtrString(""),
		EffectiveTime: util.PtrString(""),
		Parameters:    []*Parameter{},
	}
	err := RDS_CLIENT.ModifyConfigurationParameters(modifyConfigurationParametersRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyConnectionInformation(t *testing.T) {
	Endpoint := &InstanceDict{
		Port:    util.PtrInt32(int32(0)),
		VnetIp:  util.PtrString(""),
		InetIp:  util.PtrString(""),
		Address: util.PtrString(""),
	}
	modifyConnectionInformationRequest := &ModifyConnectionInformationRequest{
		SourceAppId:    util.PtrString(""),
		RoGroupId:      util.PtrString(""),
		RoGroupName:    util.PtrString(""),
		Endpoint:       Endpoint,
		LeastAppAmount: util.PtrInt32(int32(0)),
		DelayThreshold: util.PtrInt32(int32(0)),
		Port:           util.PtrInt32(int32(0)),
		VnetIp:         util.PtrString(""),
		InetIp:         util.PtrString(""),
		Address:        util.PtrString(""),
	}
	err := RDS_CLIENT.ModifyConnectionInformation(modifyConnectionInformationRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyDatabasePort(t *testing.T) {
	modifyDatabasePortRequest := &ModifyDatabasePortRequest{
		InstanceId: util.PtrString(""),
		EntryPort:  util.PtrInt32(int32(0)),
	}
	err := RDS_CLIENT.ModifyDatabasePort(modifyDatabasePortRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ModifyDescriptionInformation(t *testing.T) {
	modifyDescriptionInformationRequest := &ModifyDescriptionInformationRequest{
		InstanceId: util.PtrString(""),
		DbName:     util.PtrString(""),
		Remark:     util.PtrString(""),
	}
	err := RDS_CLIENT.ModifyDescriptionInformation(modifyDescriptionInformationRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ObtainBinlogInformation(t *testing.T) {
	obtainBinlogInformationRequest := &ObtainBinlogInformationRequest{
		InstanceId:             util.PtrString(""),
		LogId:                  util.PtrString(""),
		DownloadValidTimeInSec: util.PtrString(""),
	}
	result := &ObtainBinlogInformationResponse{}
	result, err := RDS_CLIENT.ObtainBinlogInformation(obtainBinlogInformationRequest)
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
func TestClient_ObtainSslEncryptionCertificate(t *testing.T) {
	result := &ObtainSslEncryptionCertificateResponse{}
	result, err := RDS_CLIENT.ObtainSslEncryptionCertificate()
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
func TestClient_ObtainSslEncryptionInformation(t *testing.T) {
	obtainSslEncryptionInformationRequest := &ObtainSslEncryptionInformationRequest{
		InstanceId: util.PtrString(""),
	}
	result := &ObtainSslEncryptionInformationResponse{}
	result, err := RDS_CLIENT.ObtainSslEncryptionInformation(obtainSslEncryptionInformationRequest)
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
func TestClient_PreCheckApiForMajorVersionUpgrade(t *testing.T) {
	preCheckApiForMajorVersionUpgradeRequest := &PreCheckApiForMajorVersionUpgradeRequest{
		InstanceId: util.PtrString(""),
		CheckType:  util.PtrString(""),
	}
	result := &PreCheckApiForMajorVersionUpgradeResponse{}
	result, err := RDS_CLIENT.PreCheckApiForMajorVersionUpgrade(preCheckApiForMajorVersionUpgradeRequest)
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
func TestClient_QueryAccountDetails(t *testing.T) {
	queryAccountDetailsRequest := &QueryAccountDetailsRequest{
		InstanceId:  util.PtrString(""),
		AccountName: util.PtrString(""),
	}
	result := &QueryAccountDetailsResponse{}
	result, err := RDS_CLIENT.QueryAccountDetails(queryAccountDetailsRequest)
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
func TestClient_QueryAccountList(t *testing.T) {
	queryAccountListRequest := &QueryAccountListRequest{
		InstanceId: util.PtrString(""),
	}
	result := &QueryAccountListResponse{}
	result, err := RDS_CLIENT.QueryAccountList(queryAccountListRequest)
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
func TestClient_QueryAndModifyHistory(t *testing.T) {
	queryAndModifyHistoryRequest := &QueryAndModifyHistoryRequest{
		InstanceId: util.PtrString(""),
	}
	result := &QueryAndModifyHistoryResponse{}
	result, err := RDS_CLIENT.QueryAndModifyHistory(queryAndModifyHistoryRequest)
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
func TestClient_QueryBackupDetails(t *testing.T) {
	queryBackupDetailsRequest := &QueryBackupDetailsRequest{
		InstanceId: util.PtrString(""),
		BackupId:   util.PtrString(""),
	}
	result := &QueryBackupDetailsResponse{}
	result, err := RDS_CLIENT.QueryBackupDetails(queryBackupDetailsRequest)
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
func TestClient_QueryBackupList(t *testing.T) {
	queryBackupListRequest := &QueryBackupListRequest{
		InstanceId: util.PtrString(""),
		Marker:     util.PtrString(""),
		MaxKeys:    util.PtrInt32(int32(0)),
	}
	result := &QueryBackupListResponse{}
	result, err := RDS_CLIENT.QueryBackupList(queryBackupListRequest)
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
func TestClient_QueryInstanceList(t *testing.T) {
	queryInstanceListRequest := &QueryInstanceListRequest{
		Marker:  util.PtrString(""),
		MaxKeys: util.PtrInt32(int32(0)),
		VnetIp:  util.PtrString(""),
	}
	result := &QueryInstanceListResponse{}
	result, err := RDS_CLIENT.QueryInstanceList(queryInstanceListRequest)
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
func TestClient_QueryParameterList(t *testing.T) {
	queryParameterListRequest := &QueryParameterListRequest{
		InstanceId: util.PtrString(""),
		Keyword:    util.PtrString(""),
	}
	result := &QueryParameterListResponse{}
	result, err := RDS_CLIENT.QueryParameterList(queryParameterListRequest)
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
func TestClient_QueryReadOnlyGroupDetails(t *testing.T) {
	queryReadOnlyGroupDetailsRequest := &QueryReadOnlyGroupDetailsRequest{
		SourceAppId: util.PtrString(""),
		RoGroupId:   util.PtrString(""),
	}
	result := &QueryReadOnlyGroupDetailsResponse{}
	result, err := RDS_CLIENT.QueryReadOnlyGroupDetails(queryReadOnlyGroupDetailsRequest)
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
func TestClient_QuerySubnetList(t *testing.T) {
	querySubnetListRequest := &QuerySubnetListRequest{
		ZoneName: util.PtrString(""),
		VpcId:    util.PtrString(""),
	}
	result := &QuerySubnetListResponse{}
	result, err := RDS_CLIENT.QuerySubnetList(querySubnetListRequest)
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
func TestClient_QueryTaskList(t *testing.T) {
	queryTaskListRequest := &QueryTaskListRequest{
		PageSize:     util.PtrString(""),
		PageNo:       util.PtrString(""),
		InstanceId:   util.PtrString(""),
		InstanceName: util.PtrString(""),
		TaskId:       util.PtrInt32(int32(0)),
		TaskType:     util.PtrString(""),
		TaskStatus:   util.PtrString(""),
		StartTime:    util.PtrString(""),
		EndTime:      util.PtrString(""),
	}
	result := &QueryTaskListResponse{}
	result, err := RDS_CLIENT.QueryTaskList(queryTaskListRequest)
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
func TestClient_QueryTheDetailsOfTheSpecifiedInstance(t *testing.T) {
	queryTheDetailsOfTheSpecifiedInstanceRequest := &QueryTheDetailsOfTheSpecifiedInstanceRequest{
		InstanceId: util.PtrString(""),
	}
	result := &QueryTheDetailsOfTheSpecifiedInstanceResponse{}
	result, err := RDS_CLIENT.QueryTheDetailsOfTheSpecifiedInstance(queryTheDetailsOfTheSpecifiedInstanceRequest)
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
func TestClient_QueryTheListOfAvailableZones(t *testing.T) {
	result := &QueryTheListOfAvailableZonesResponse{}
	result, err := RDS_CLIENT.QueryTheListOfAvailableZones()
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
func TestClient_QueryTheListOfRecycleBinInstances(t *testing.T) {
	queryTheListOfRecycleBinInstancesRequest := &QueryTheListOfRecycleBinInstancesRequest{
		Marker:  util.PtrString(""),
		MaxKeys: util.PtrInt32(int32(0)),
	}
	result := &QueryTheListOfRecycleBinInstancesResponse{}
	result, err := RDS_CLIENT.QueryTheListOfRecycleBinInstances(queryTheListOfRecycleBinInstancesRequest)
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
func TestClient_ReadOnlyGroupReLoadBalancing(t *testing.T) {
	readOnlyGroupReLoadBalancingRequest := &ReadOnlyGroupReLoadBalancingRequest{
		SourceAppId: util.PtrString(""),
		RoGroupId:   util.PtrString(""),
	}
	err := RDS_CLIENT.ReadOnlyGroupReLoadBalancing(readOnlyGroupReLoadBalancingRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ReadOnlyInstanceAddedToReadOnlyGroup(t *testing.T) {
	readOnlyInstanceAddedToReadOnlyGroupRequest := &ReadOnlyInstanceAddedToReadOnlyGroupRequest{
		SourceAppId:     util.PtrString(""),
		RoGroupId:       util.PtrString(""),
		ReadReplicaList: []*AppList{},
	}
	err := RDS_CLIENT.ReadOnlyInstanceAddedToReadOnlyGroup(readOnlyInstanceAddedToReadOnlyGroupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ReadOnlyInstanceLeavesReadOnlyGroup(t *testing.T) {
	readOnlyInstanceLeavesReadOnlyGroupRequest := &ReadOnlyInstanceLeavesReadOnlyGroupRequest{
		SourceAppId:     util.PtrString(""),
		RoGroupId:       util.PtrString(""),
		ReadReplicaList: []*string{},
	}
	err := RDS_CLIENT.ReadOnlyInstanceLeavesReadOnlyGroup(readOnlyInstanceLeavesReadOnlyGroupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ReleaseInstance(t *testing.T) {
	releaseInstanceRequest := &ReleaseInstanceRequest{
		InstanceIds: util.PtrString(""),
	}
	result := &ReleaseInstanceResponse{}
	result, err := RDS_CLIENT.ReleaseInstance(releaseInstanceRequest)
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
func TestClient_RenewalExample(t *testing.T) {
	renewalExampleRequest := &RenewalExampleRequest{
		Duration:    util.PtrInt32(int32(0)),
		InstanceIds: []*string{},
	}
	result := &RenewalExampleResponse{}
	result, err := RDS_CLIENT.RenewalExample(renewalExampleRequest)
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
func TestClient_RestartTheInstance(t *testing.T) {
	restartTheInstanceRequest := &RestartTheInstanceRequest{
		InstanceId:    util.PtrString(""),
		EffectiveTime: util.PtrString(""),
	}
	err := RDS_CLIENT.RestartTheInstance(restartTheInstanceRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestoreLibraryTablesBasedOnBackupSets(t *testing.T) {
	restoreLibraryTablesBasedOnBackupSetsRequest := &RestoreLibraryTablesBasedOnBackupSetsRequest{
		InstanceId:       util.PtrString(""),
		SourceInstanceId: util.PtrString(""),
		TargetInstanceId: util.PtrString(""),
		SnapshotId:       util.PtrString(""),
		Data:             []*RecoveryToSourceInstanceModel{},
		DbName:           util.PtrString(""),
		NewDbname:        util.PtrString(""),
		RestoreMode:      util.PtrString(""),
		Tables:           []*RecoveryToSourceInstanceTableModel{},
		TableName:        util.PtrString(""),
		NewTablename:     util.PtrString(""),
	}
	err := RDS_CLIENT.RestoreLibraryTablesBasedOnBackupSets(restoreLibraryTablesBasedOnBackupSetsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestoreTheDatabaseTableByTimePoint(t *testing.T) {
	restoreTheDatabaseTableByTimePointRequest := &RestoreTheDatabaseTableByTimePointRequest{
		InstanceId:       util.PtrString(""),
		SourceInstanceId: util.PtrString(""),
		TargetInstanceId: util.PtrString(""),
		Datetime:         util.PtrString(""),
		Data:             []*RecoveryToSourceInstanceModel{},
		DbName:           util.PtrString(""),
		NewDbname:        util.PtrString(""),
		RestoreMode:      util.PtrString(""),
		Tables:           []*RecoveryToSourceInstanceTableModel{},
		TableName:        util.PtrString(""),
		NewTablename:     util.PtrString(""),
	}
	err := RDS_CLIENT.RestoreTheDatabaseTableByTimePoint(restoreTheDatabaseTableByTimePointRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RetrieveDatabaseList(t *testing.T) {
	retrieveDatabaseListRequest := &RetrieveDatabaseListRequest{
		InstanceId: util.PtrString(""),
	}
	result := &RetrieveDatabaseListResponse{}
	result, err := RDS_CLIENT.RetrieveDatabaseList(retrieveDatabaseListRequest)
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
func TestClient_RetrieveInstanceAutoScalingConfig(t *testing.T) {
	retrieveInstanceAutoScalingConfigRequest := &RetrieveInstanceAutoScalingConfigRequest{
		InstanceId: util.PtrString(""),
	}
	result := &RetrieveInstanceAutoScalingConfigResponse{}
	result, err := RDS_CLIENT.RetrieveInstanceAutoScalingConfig(retrieveInstanceAutoScalingConfigRequest)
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
func TestClient_RetrieveTheBinlogList(t *testing.T) {
	retrieveTheBinlogListRequest := &RetrieveTheBinlogListRequest{
		InstanceId: util.PtrString(""),
		Datetime:   util.PtrString(""),
	}
	result := &RetrieveTheBinlogListResponse{}
	result, err := RDS_CLIENT.RetrieveTheBinlogList(retrieveTheBinlogListRequest)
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
func TestClient_SetEncryptionPolicyApi(t *testing.T) {
	BackupPolicy := &UpdateEncryptPolicyRequest{
		EncryptStrategy: &EncryptPolicyRequest{
			EncryptEnable:            util.PtrBool(false),
			KeyManagementType:        util.PtrString(""),
			KeyManagementServiceName: util.PtrString(""),
			SecretKeyID:              util.PtrString(""),
		},
	}
	setEncryptionPolicyApiRequest := &SetEncryptionPolicyApiRequest{
		InstanceId:   util.PtrString(""),
		BackupPolicy: BackupPolicy,
	}
	err := RDS_CLIENT.SetEncryptionPolicyApi(setEncryptionPolicyApiRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_SlowLogList(t *testing.T) {
	slowLogListRequest := &SlowLogListRequest{
		InstanceId: util.PtrString(""),
		Datetime:   util.PtrString(""),
	}
	result := &SlowLogListResponse{}
	result, err := RDS_CLIENT.SlowLogList(slowLogListRequest)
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
func TestClient_TableGranularityQueryUserDetailsApi(t *testing.T) {
	tableGranularityQueryUserDetailsApiRequest := &TableGranularityQueryUserDetailsApiRequest{
		InstanceId: util.PtrString(""),
		User:       util.PtrString(""),
		Host:       util.PtrString(""),
	}
	result := &TableGranularityQueryUserDetailsApiResponse{}
	result, err := RDS_CLIENT.TableGranularityQueryUserDetailsApi(tableGranularityQueryUserDetailsApiRequest)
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
func TestClient_TableGranularityQueryUserListApi(t *testing.T) {
	tableGranularityQueryUserListApiRequest := &TableGranularityQueryUserListApiRequest{
		InstanceId: util.PtrString(""),
	}
	result := &TableGranularityQueryUserListApiResponse{}
	result, err := RDS_CLIENT.TableGranularityQueryUserListApi(tableGranularityQueryUserListApiRequest)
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
func TestClient_TableGranularityUpdateUserDescriptionApi(t *testing.T) {
	tableGranularityUpdateUserDescriptionApiRequest := &TableGranularityUpdateUserDescriptionApiRequest{
		InstanceId: util.PtrString(""),
		User:       util.PtrString(""),
		Host:       util.PtrString(""),
		Remark:     util.PtrString(""),
	}
	err := RDS_CLIENT.TableGranularityUpdateUserDescriptionApi(tableGranularityUpdateUserDescriptionApiRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_TargetRegionMappingListApi(t *testing.T) {
	targetRegionMappingListApiRequest := &TargetRegionMappingListApiRequest{
		InstanceId: util.PtrString(""),
	}
	result := &TargetRegionMappingListApiResponse{}
	result, err := RDS_CLIENT.TargetRegionMappingListApi(targetRegionMappingListApiRequest)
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
func TestClient_TransformationExample(t *testing.T) {
	transformationExampleRequest := &TransformationExampleRequest{
		InstanceId:          util.PtrString(""),
		CpuCount:            util.PtrInt32(int32(0)),
		MemoryCapacity:      util.PtrInt32(int32(0)),
		VolumeCapacity:      util.PtrInt32(int32(0)),
		AllocatedMemoryInMB: util.PtrInt32(int32(0)),
		NodeAmount:          util.PtrInt32(int32(0)),
		IsDirectPay:         util.PtrBool(false),
		IsEnhanced:          util.PtrBool(false),
		EffectiveTime:       util.PtrString(""),
		MasterAzone:         util.PtrString(""),
		BackupAzone:         util.PtrString(""),
		DiskIoType:          util.PtrString(""),
		SubnetId:            util.PtrString(""),
		EdgeSubnetId:        util.PtrString(""),
		Subnets:             []*SubnetMap{},
	}
	result := &TransformationExampleResponse{}
	result, err := RDS_CLIENT.TransformationExample(transformationExampleRequest)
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
func TestClient_TurnOnOrOffThePublicNetwork(t *testing.T) {
	turnOnOrOffThePublicNetworkRequest := &TurnOnOrOffThePublicNetworkRequest{
		SourceAppId:        util.PtrString(""),
		RoGroupId:          util.PtrString(""),
		PubliclyAccessible: util.PtrBool(false),
	}
	err := RDS_CLIENT.TurnOnOrOffThePublicNetwork(turnOnOrOffThePublicNetworkRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateAutomaticStorageExpansionConfiguration(t *testing.T) {
	updateAutomaticStorageExpansionConfigurationRequest := &UpdateAutomaticStorageExpansionConfigurationRequest{
		InstanceId:         util.PtrString(""),
		Action:             util.PtrString(""),
		FreeSpaceThreshold: util.PtrInt32(int32(0)),
		DiskMaxLimit:       util.PtrInt32(int32(0)),
	}
	err := RDS_CLIENT.UpdateAutomaticStorageExpansionConfiguration(updateAutomaticStorageExpansionConfigurationRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateInstanceConnectionInformation(t *testing.T) {
	updateInstanceConnectionInformationRequest := &UpdateInstanceConnectionInformationRequest{
		InstanceId: util.PtrString(""),
		Address:    util.PtrString(""),
	}
	err := RDS_CLIENT.UpdateInstanceConnectionInformation(updateInstanceConnectionInformationRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateInstanceName(t *testing.T) {
	updateInstanceNameRequest := &UpdateInstanceNameRequest{
		InstanceId:   util.PtrString(""),
		InstanceName: util.PtrString(""),
	}
	err := RDS_CLIENT.UpdateInstanceName(updateInstanceNameRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateInstancePublicNetworkAccessStatus(t *testing.T) {
	updateInstancePublicNetworkAccessStatusRequest := &UpdateInstancePublicNetworkAccessStatusRequest{
		InstanceId:   util.PtrString(""),
		PublicAccess: util.PtrBool(false),
	}
	err := RDS_CLIENT.UpdateInstancePublicNetworkAccessStatus(updateInstancePublicNetworkAccessStatusRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateInstanceSynchronizationMode(t *testing.T) {
	updateInstanceSynchronizationModeRequest := &UpdateInstanceSynchronizationModeRequest{
		InstanceId: util.PtrString(""),
		SyncMode:   util.PtrString(""),
	}
	err := RDS_CLIENT.UpdateInstanceSynchronizationMode(updateInstanceSynchronizationModeRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateTimeWindow(t *testing.T) {
	updateTimeWindowRequest := &UpdateTimeWindowRequest{
		InstanceId:        util.PtrString(""),
		MaintainStartTime: util.PtrString(""),
		MaintainDuration:  util.PtrInt32(int32(0)),
	}
	err := RDS_CLIENT.UpdateTimeWindow(updateTimeWindowRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateWhitelist(t *testing.T) {
	updateWhitelistRequest := &UpdateWhitelistRequest{
		InstanceId:  util.PtrString(""),
		Action:      util.PtrString(""),
		SecurityIps: []*string{},
		Tag:         util.PtrString(""),
	}
	err := RDS_CLIENT.UpdateWhitelist(updateWhitelistRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_VersionUpgradeMigrationEvaluationApi(t *testing.T) {
	versionUpgradeMigrationEvaluationApiRequest := &VersionUpgradeMigrationEvaluationApiRequest{
		InstanceId: util.PtrString(""),
	}
	result := &VersionUpgradeMigrationEvaluationApiResponse{}
	result, err := RDS_CLIENT.VersionUpgradeMigrationEvaluationApi(versionUpgradeMigrationEvaluationApiRequest)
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
func TestClient_ViewInstanceUpgradableMinorVersions(t *testing.T) {
	viewInstanceUpgradableMinorVersionsRequest := &ViewInstanceUpgradableMinorVersionsRequest{
		InstanceId: util.PtrString(""),
		Locale:     util.PtrString(""),
	}
	result := &ViewInstanceUpgradableMinorVersionsResponse{}
	result, err := RDS_CLIENT.ViewInstanceUpgradableMinorVersions(viewInstanceUpgradableMinorVersionsRequest)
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
