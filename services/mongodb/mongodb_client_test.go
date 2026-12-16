package mongodb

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
	MONGODB_CLIENT *Client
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
	MONGODB_CLIENT, _ = NewClient(confObj.AK, confObj.SK, confObj.Endpoint)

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

func TestClient_AddReadOnlyNodesToReplicaSetInstances(t *testing.T) {
	Subnet := &SubnetModel{
		ZoneName: util.PtrString(""),
		SubnetId: util.PtrString(""),
	}
	addReadOnlyNodesToReplicaSetInstancesRequest := &AddReadOnlyNodesToReplicaSetInstancesRequest{
		ClientToken:     util.PtrString(""),
		DbInstanceId:    util.PtrString(""),
		ReadonlyNodeNum: util.PtrInt32(int32(0)),
		Subnet:          Subnet,
	}
	result := &AddReadOnlyNodesToReplicaSetInstancesResponse{}
	result, err := MONGODB_CLIENT.AddReadOnlyNodesToReplicaSetInstances(addReadOnlyNodesToReplicaSetInstancesRequest)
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
func TestClient_AddShardSetInstanceComponent(t *testing.T) {
	addShardSetInstanceComponentRequest := &AddShardSetInstanceComponentRequest{
		ClientToken:        util.PtrString(""),
		DbInstanceId:       util.PtrString(""),
		NodeCpuCount:       util.PtrInt32(int32(0)),
		NodeMemoryCapacity: util.PtrInt32(int32(0)),
		NodeStorage:        util.PtrInt32(int32(0)),
		NodeType:           util.PtrString(""),
		PurchaseCount:      util.PtrInt32(int32(0)),
	}
	result := &AddShardSetInstanceComponentResponse{}
	result, err := MONGODB_CLIENT.AddShardSetInstanceComponent(addShardSetInstanceComponentRequest)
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
func TestClient_ApplyForInternalNetworkAccessToShardAndConfigServerComponents(t *testing.T) {
	applyForInternalNetworkAccessToShardAndConfigServerComponentsRequest := &ApplyForInternalNetworkAccessToShardAndConfigServerComponentsRequest{
		InstanceId:      util.PtrString(""),
		DbInstanceId:    util.PtrString(""),
		NodeIds:         []*string{},
		AccountPassword: util.PtrString(""),
	}
	err := MONGODB_CLIENT.ApplyForInternalNetworkAccessToShardAndConfigServerComponents(applyForInternalNetworkAccessToShardAndConfigServerComponentsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ApplyParameterTemplatesToInstances(t *testing.T) {
	applyParameterTemplatesToInstancesRequest := &ApplyParameterTemplatesToInstancesRequest{
		InstanceId:    util.PtrString(""),
		TemplateId:    util.PtrString(""),
		ExecutionMode: util.PtrString(""),
	}
	err := MONGODB_CLIENT.ApplyParameterTemplatesToInstances(applyParameterTemplatesToInstancesRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_BillingServiceSuspension(t *testing.T) {
	billingServiceSuspensionRequest := &BillingServiceSuspensionRequest{
		DbInstanceId: util.PtrString(""),
	}
	err := MONGODB_CLIENT.BillingServiceSuspension(billingServiceSuspensionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_BindUnbindTags(t *testing.T) {
	bindUnbindTagsRequest := &BindUnbindTagsRequest{
		Action:       util.PtrString(""),
		DbInstanceId: util.PtrString(""),
		Tags:         []*Tag{},
	}
	err := MONGODB_CLIENT.BindUnbindTags(bindUnbindTagsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeAccountPassword(t *testing.T) {
	changeAccountPasswordRequest := &ChangeAccountPasswordRequest{
		DbInstanceId:    util.PtrString(""),
		AccountPassword: util.PtrString(""),
		AccountName:     util.PtrString(""),
	}
	err := MONGODB_CLIENT.ChangeAccountPassword(changeAccountPasswordRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeBackupNotes(t *testing.T) {
	changeBackupNotesRequest := &ChangeBackupNotesRequest{
		DbInstanceId:      util.PtrString(""),
		BackupId:          util.PtrString(""),
		BackupDescription: util.PtrString(""),
	}
	err := MONGODB_CLIENT.ChangeBackupNotes(changeBackupNotesRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeBackupStrategy(t *testing.T) {
	changeBackupStrategyRequest := &ChangeBackupStrategyRequest{
		DbInstanceId:              util.PtrString(""),
		AutoBackupEnable:          util.PtrString(""),
		PreferredBackupPeriod:     util.PtrString(""),
		PreferredBackupTime:       util.PtrString(""),
		BackupMethod:              util.PtrString(""),
		EnableIncrementBackup:     util.PtrInt32(int32(0)),
		BackupRetentionPeriod:     util.PtrInt32(int32(0)),
		IncrBackupRetentionPeriod: util.PtrInt32(int32(0)),
	}
	err := MONGODB_CLIENT.ChangeBackupStrategy(changeBackupStrategyRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeInstanceName(t *testing.T) {
	changeInstanceNameRequest := &ChangeInstanceNameRequest{
		DbInstanceId:   util.PtrString(""),
		DbInstanceName: util.PtrString(""),
	}
	err := MONGODB_CLIENT.ChangeInstanceName(changeInstanceNameRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeShardInstanceConfiguration(t *testing.T) {
	changeShardInstanceConfigurationRequest := &ChangeShardInstanceConfigurationRequest{
		ClientToken:        util.PtrString(""),
		DbInstanceId:       util.PtrString(""),
		NodeId:             util.PtrString(""),
		NodeCpuCount:       util.PtrInt32(int32(0)),
		NodeMemoryCapacity: util.PtrInt32(int32(0)),
		NodeStorage:        util.PtrInt32(int32(0)),
	}
	err := MONGODB_CLIENT.ChangeShardInstanceConfiguration(changeShardInstanceConfigurationRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeTheInstanceComponentNameOfTheShardSet(t *testing.T) {
	changeTheInstanceComponentNameOfTheShardSetRequest := &ChangeTheInstanceComponentNameOfTheShardSetRequest{
		DbInstanceId: util.PtrString(""),
		NodeId:       util.PtrString(""),
		NodeName:     util.PtrString(""),
	}
	err := MONGODB_CLIENT.ChangeTheInstanceComponentNameOfTheShardSet(changeTheInstanceComponentNameOfTheShardSetRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ChangeTheInstanceConfigurationOfTheReplicaSet(t *testing.T) {
	changeTheInstanceConfigurationOfTheReplicaSetRequest := &ChangeTheInstanceConfigurationOfTheReplicaSetRequest{
		ClientToken:              util.PtrString(""),
		DbInstanceId:             util.PtrString(""),
		DbInstanceCpuCount:       util.PtrInt32(int32(0)),
		DbInstanceMemoryCapacity: util.PtrInt32(int32(0)),
		DbInstanceStorage:        util.PtrInt32(int32(0)),
		VotingMemberNum:          util.PtrInt32(int32(0)),
	}
	err := MONGODB_CLIENT.ChangeTheInstanceConfigurationOfTheReplicaSet(changeTheInstanceConfigurationOfTheReplicaSetRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CheckTheWhitelist(t *testing.T) {
	checkTheWhitelistRequest := &CheckTheWhitelistRequest{
		DbInstanceId: util.PtrString(""),
	}
	result := &CheckTheWhitelistResponse{}
	result, err := MONGODB_CLIENT.CheckTheWhitelist(checkTheWhitelistRequest)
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
func TestClient_CreateAReplicaSetInstance(t *testing.T) {
	Billing := &Billing{
		PaymentTiming: util.PtrString(""),
		Reservation:   nil,
	}
	Subnets := &SubnetModel{
		ZoneName: util.PtrString(""),
		SubnetId: util.PtrString(""),
	}
	Tags := &TagModel{
		TagKey:   util.PtrString(""),
		TagValue: util.PtrString(""),
	}
	createAReplicaSetInstanceRequest := &CreateAReplicaSetInstanceRequest{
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
	result := &CreateAReplicaSetInstanceResponse{}
	result, err := MONGODB_CLIENT.CreateAReplicaSetInstance(createAReplicaSetInstanceRequest)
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
func TestClient_CreateBackup(t *testing.T) {
	createBackupRequest := &CreateBackupRequest{
		DbInstanceId:      util.PtrString(""),
		BackupMethod:      util.PtrString(""),
		BackupDescription: util.PtrString(""),
	}
	result := &CreateBackupResponse{}
	result, err := MONGODB_CLIENT.CreateBackup(createBackupRequest)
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
func TestClient_CreateCustomParameterTemplate(t *testing.T) {
	Parameters := &Array{
		Name:               util.PtrString(""),
		Value:              util.PtrString(""),
		Uuid:               util.PtrString(""),
		InstanceName:       util.PtrString(""),
		InstanceId:         util.PtrString(""),
		InstanceUuid:       util.PtrString(""),
		Region:             util.PtrString(""),
		Zone:               util.PtrString(""),
		Status:             util.PtrString(""),
		CreateTime:         util.PtrString(""),
		ApplyTime:          util.PtrString(""),
		Deleted:            util.PtrBool(false),
		DefaultValue:       util.PtrString(""),
		Candidates:         util.PtrString(""),
		NeedRestart:        util.PtrBool(false),
		Modifiable:         util.PtrBool(false),
		DescriptionChinese: util.PtrString(""),
		DescriptionEnglish: util.PtrString(""),
	}
	createCustomParameterTemplateRequest := &CreateCustomParameterTemplateRequest{
		Name:             util.PtrString(""),
		ClusterType:      util.PtrString(""),
		EngineVersion:    util.PtrString(""),
		Description:      util.PtrString(""),
		SourceTemplateId: util.PtrString(""),
		Parameters:       Parameters,
		ParametersName:   util.PtrString(""),
		ParametersValue:  util.PtrString(""),
	}
	err := MONGODB_CLIENT.CreateCustomParameterTemplate(createCustomParameterTemplateRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateShardSetInstance(t *testing.T) {
	Billing := &Billing{
		PaymentTiming: util.PtrString(""),
		Reservation:   nil,
	}
	createShardSetInstanceRequest := &CreateShardSetInstanceRequest{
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
		Subnets:              []*SubnetModel{},
		RestoreTime:          util.PtrString(""),
		ResGroupId:           util.PtrString(""),
		Tags:                 []*TagModel{},
	}
	result := &CreateShardSetInstanceResponse{}
	result, err := MONGODB_CLIENT.CreateShardSetInstance(createShardSetInstanceRequest)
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
func TestClient_CreateUser(t *testing.T) {
	createUserRequest := &CreateUserRequest{
		InstanceId:  util.PtrString(""),
		Name:        util.PtrString(""),
		Password:    util.PtrString(""),
		Description: util.PtrString(""),
		Roles:       []*RoleInfo{},
	}
	err := MONGODB_CLIENT.CreateUser(createUserRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateUserDatabase(t *testing.T) {
	createUserDatabaseRequest := &CreateUserDatabaseRequest{
		InstanceId:     util.PtrString(""),
		Name:           util.PtrString(""),
		CollectionName: util.PtrString(""),
		Description:    util.PtrString(""),
	}
	err := MONGODB_CLIENT.CreateUserDatabase(createUserDatabaseRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_CreateWhitelistGrouping(t *testing.T) {
	createWhitelistGroupingRequest := &CreateWhitelistGroupingRequest{
		InstanceId: util.PtrString(""),
		Name:       util.PtrString(""),
		Ips:        []*string{},
	}
	result := &CreateWhitelistGroupingResponse{}
	result, err := MONGODB_CLIENT.CreateWhitelistGrouping(createWhitelistGroupingRequest)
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
func TestClient_DeleteBackup(t *testing.T) {
	deleteBackupRequest := &DeleteBackupRequest{
		DbInstanceId: util.PtrString(""),
		BackupId:     util.PtrString(""),
	}
	err := MONGODB_CLIENT.DeleteBackup(deleteBackupRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteCustomParameterTemplate(t *testing.T) {
	deleteCustomParameterTemplateRequest := &DeleteCustomParameterTemplateRequest{
		TemplateId: util.PtrString(""),
	}
	err := MONGODB_CLIENT.DeleteCustomParameterTemplate(deleteCustomParameterTemplateRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteUser(t *testing.T) {
	deleteUserRequest := &DeleteUserRequest{
		InstanceId: util.PtrString(""),
		Name:       util.PtrString(""),
	}
	err := MONGODB_CLIENT.DeleteUser(deleteUserRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteUserDatabase(t *testing.T) {
	deleteUserDatabaseRequest := &DeleteUserDatabaseRequest{
		InstanceId: util.PtrString(""),
		Name:       util.PtrString(""),
	}
	err := MONGODB_CLIENT.DeleteUserDatabase(deleteUserDatabaseRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_DeleteWhitelistGrouping(t *testing.T) {
	deleteWhitelistGroupingRequest := &DeleteWhitelistGroupingRequest{
		InstanceId: util.PtrString(""),
		Uuid:       util.PtrString(""),
	}
	result := &DeleteWhitelistGroupingResponse{}
	result, err := MONGODB_CLIENT.DeleteWhitelistGrouping(deleteWhitelistGroupingRequest)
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
func TestClient_EnableAuditLogService(t *testing.T) {
	enableAuditLogServiceRequest := &EnableAuditLogServiceRequest{
		InstanceId:  util.PtrString(""),
		Type:        util.PtrString(""),
		MongodbType: util.PtrString(""),
	}
	err := MONGODB_CLIENT.EnableAuditLogService(enableAuditLogServiceRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_GetReadOnlyNodeList(t *testing.T) {
	getReadOnlyNodeListRequest := &GetReadOnlyNodeListRequest{
		DbInstanceId: util.PtrString(""),
	}
	result := &GetReadOnlyNodeListResponse{}
	result, err := MONGODB_CLIENT.GetReadOnlyNodeList(getReadOnlyNodeListRequest)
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
func TestClient_MasterSlaveSwitchingOfReplicaSetInstances(t *testing.T) {
	masterSlaveSwitchingOfReplicaSetInstancesRequest := &MasterSlaveSwitchingOfReplicaSetInstancesRequest{
		DbInstanceId: util.PtrString(""),
	}
	err := MONGODB_CLIENT.MasterSlaveSwitchingOfReplicaSetInstances(masterSlaveSwitchingOfReplicaSetInstancesRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_MasterSlaveSwitchingOfShardInstanceComponents(t *testing.T) {
	masterSlaveSwitchingOfShardInstanceComponentsRequest := &MasterSlaveSwitchingOfShardInstanceComponentsRequest{
		DbInstanceId: util.PtrString(""),
		NodeId:       util.PtrString(""),
	}
	err := MONGODB_CLIENT.MasterSlaveSwitchingOfShardInstanceComponents(masterSlaveSwitchingOfShardInstanceComponentsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_MigrationOfAvailabilityZone(t *testing.T) {
	Subnets := &SubnetModel{
		ZoneName: util.PtrString(""),
		SubnetId: util.PtrString(""),
	}
	Members := &MemberMode{
		SubnetId: util.PtrString(""),
		Role:     util.PtrString(""),
	}
	migrationOfAvailabilityZoneRequest := &MigrationOfAvailabilityZoneRequest{
		DbInstanceId: util.PtrString(""),
		Subnets:      Subnets,
		SubnetId:     util.PtrString(""),
		ZoneName:     util.PtrString(""),
		Members:      Members,
		Role:         util.PtrString(""),
	}
	err := MONGODB_CLIENT.MigrationOfAvailabilityZone(migrationOfAvailabilityZoneRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_MinorVersionUpgrade(t *testing.T) {
	minorVersionUpgradeRequest := &MinorVersionUpgradeRequest{
		InstanceId:    util.PtrString(""),
		ExecutionMode: util.PtrString(""),
	}
	result := &MinorVersionUpgradeResponse{}
	result, err := MONGODB_CLIENT.MinorVersionUpgrade(minorVersionUpgradeRequest)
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
func TestClient_ModifySecurityGroupBindOrUnbind(t *testing.T) {
	modifySecurityGroupBindOrUnbindRequest := &ModifySecurityGroupBindOrUnbindRequest{
		InstanceId:       util.PtrString(""),
		Action:           util.PtrString(""),
		SecurityGroupIds: []*string{},
	}
	err := MONGODB_CLIENT.ModifySecurityGroupBindOrUnbind(modifySecurityGroupBindOrUnbindRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ObtainRecoverableTimeIntervals(t *testing.T) {
	obtainRecoverableTimeIntervalsRequest := &ObtainRecoverableTimeIntervalsRequest{
		DbInstanceId: util.PtrString(""),
	}
	result := &ObtainRecoverableTimeIntervalsResponse{}
	result, err := MONGODB_CLIENT.ObtainRecoverableTimeIntervals(obtainRecoverableTimeIntervalsRequest)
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
func TestClient_OpenOperationLog(t *testing.T) {
	openOperationLogRequest := &OpenOperationLogRequest{
		DbInstanceId: util.PtrString(""),
		MongodbType:  util.PtrString(""),
	}
	err := MONGODB_CLIENT.OpenOperationLog(openOperationLogRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_PutASingleInstanceIntoTheRecycleBin(t *testing.T) {
	putASingleInstanceIntoTheRecycleBinRequest := &PutASingleInstanceIntoTheRecycleBinRequest{
		DbInstanceId: util.PtrString(""),
	}
	err := MONGODB_CLIENT.PutASingleInstanceIntoTheRecycleBin(putASingleInstanceIntoTheRecycleBinRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_PutMultipleInstancesIntoTheRecycleBin(t *testing.T) {
	putMultipleInstancesIntoTheRecycleBinRequest := &PutMultipleInstancesIntoTheRecycleBinRequest{
		DbInstanceIds: util.PtrString(""),
	}
	err := MONGODB_CLIENT.PutMultipleInstancesIntoTheRecycleBin(putMultipleInstancesIntoTheRecycleBinRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_QueryAuditLogRecords(t *testing.T) {
	queryAuditLogRecordsRequest := &QueryAuditLogRecordsRequest{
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
	result := &QueryAuditLogRecordsResponse{}
	result, err := MONGODB_CLIENT.QueryAuditLogRecords(queryAuditLogRecordsRequest)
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
		DbInstanceId: util.PtrString(""),
		BackupId:     util.PtrString(""),
	}
	result := &QueryBackupDetailsResponse{}
	result, err := MONGODB_CLIENT.QueryBackupDetails(queryBackupDetailsRequest)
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
		DbInstanceId: util.PtrString(""),
		Marker:       util.PtrString(""),
		MaxKeys:      util.PtrInt32(int32(0)),
	}
	result := &QueryBackupListResponse{}
	result, err := MONGODB_CLIENT.QueryBackupList(queryBackupListRequest)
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
func TestClient_QueryBackupStrategy(t *testing.T) {
	queryBackupStrategyRequest := &QueryBackupStrategyRequest{
		DbInstanceId: util.PtrString(""),
	}
	result := &QueryBackupStrategyResponse{}
	result, err := MONGODB_CLIENT.QueryBackupStrategy(queryBackupStrategyRequest)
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
func TestClient_QueryErrorLogs(t *testing.T) {
	queryErrorLogsRequest := &QueryErrorLogsRequest{
		InstanceId:           util.PtrString(""),
		QueryErrorLogRecords: util.PtrString(""),
		MemberId:             util.PtrString(""),
		StartTime:            util.PtrString(""),
		EndTime:              util.PtrString(""),
		Limit:                util.PtrInt32(int32(0)),
		Marker:               util.PtrString(""),
	}
	result := &QueryErrorLogsResponse{}
	result, err := MONGODB_CLIENT.QueryErrorLogs(queryErrorLogsRequest)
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
func TestClient_QueryInstanceDetails(t *testing.T) {
	queryInstanceDetailsRequest := &QueryInstanceDetailsRequest{
		DbInstanceId: util.PtrString(""),
	}
	result := &QueryInstanceDetailsResponse{}
	result, err := MONGODB_CLIENT.QueryInstanceDetails(queryInstanceDetailsRequest)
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
		Marker:         util.PtrString(""),
		MaxKeys:        util.PtrInt32(int32(0)),
		EngineVersion:  util.PtrString(""),
		StorageEngine:  util.PtrString(""),
		DbInstanceType: util.PtrString(""),
		Ip:             util.PtrString(""),
	}
	result := &QueryInstanceListResponse{}
	result, err := MONGODB_CLIENT.QueryInstanceList(queryInstanceListRequest)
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
func TestClient_QueryParameterTemplateApplicationRecords(t *testing.T) {
	queryParameterTemplateApplicationRecordsRequest := &QueryParameterTemplateApplicationRecordsRequest{
		TemplateId: util.PtrString(""),
		PageNo:     util.PtrInt32(int32(0)),
		PageSize:   util.PtrInt32(int32(0)),
	}
	result := &QueryParameterTemplateApplicationRecordsResponse{}
	result, err := MONGODB_CLIENT.QueryParameterTemplateApplicationRecords(queryParameterTemplateApplicationRecordsRequest)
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
func TestClient_QueryParameterTemplateDetails(t *testing.T) {
	queryParameterTemplateDetailsRequest := &QueryParameterTemplateDetailsRequest{
		TemplateId: util.PtrString(""),
	}
	result := &QueryParameterTemplateDetailsResponse{}
	result, err := MONGODB_CLIENT.QueryParameterTemplateDetails(queryParameterTemplateDetailsRequest)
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
func TestClient_QueryParameterTemplateList(t *testing.T) {
	queryParameterTemplateListRequest := &QueryParameterTemplateListRequest{
		Type:          util.PtrString(""),
		ClusterType:   util.PtrString(""),
		EngineVersion: util.PtrString(""),
	}
	result := &QueryParameterTemplateListResponse{}
	result, err := MONGODB_CLIENT.QueryParameterTemplateList(queryParameterTemplateListRequest)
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
func TestClient_QueryRegion(t *testing.T) {
	result := &QueryRegionResponse{}
	result, err := MONGODB_CLIENT.QueryRegion()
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
func TestClient_QueryTheListOfRunningLogs(t *testing.T) {
	queryTheListOfRunningLogsRequest := &QueryTheListOfRunningLogsRequest{
		DbInstanceId: util.PtrString(""),
		MemberId:     util.PtrString(""),
		Type:         util.PtrString(""),
		StartTime:    util.PtrString(""),
		EndTime:      util.PtrString(""),
	}
	result := &QueryTheListOfRunningLogsResponse{}
	result, err := MONGODB_CLIENT.QueryTheListOfRunningLogs(queryTheListOfRunningLogsRequest)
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
func TestClient_QueryTheSecurityGroupListInTheWhitelist(t *testing.T) {
	queryTheSecurityGroupListInTheWhitelistRequest := &QueryTheSecurityGroupListInTheWhitelistRequest{
		InstanceId:                    util.PtrString(""),
		ListSecurityGroupsInWhitelist: util.PtrString(""),
	}
	result := &QueryTheSecurityGroupListInTheWhitelistResponse{}
	result, err := MONGODB_CLIENT.QueryTheSecurityGroupListInTheWhitelist(queryTheSecurityGroupListInTheWhitelistRequest)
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
func TestClient_QueryTheWhitelistGroupingList(t *testing.T) {
	queryTheWhitelistGroupingListRequest := &QueryTheWhitelistGroupingListRequest{
		InstanceId: util.PtrString(""),
	}
	result := &QueryTheWhitelistGroupingListResponse{}
	result, err := MONGODB_CLIENT.QueryTheWhitelistGroupingList(queryTheWhitelistGroupingListRequest)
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
func TestClient_RemoveFromRecycleBin(t *testing.T) {
	removeFromRecycleBinRequest := &RemoveFromRecycleBinRequest{
		DbInstanceIds: util.PtrString(""),
	}
	err := MONGODB_CLIENT.RemoveFromRecycleBin(removeFromRecycleBinRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RemoveFromWhitelist(t *testing.T) {
	removeFromWhitelistRequest := &RemoveFromWhitelistRequest{
		DbInstanceId: util.PtrString(""),
		SecurityIps:  []*string{},
	}
	err := MONGODB_CLIENT.RemoveFromWhitelist(removeFromWhitelistRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestartASingleInstance(t *testing.T) {
	restartASingleInstanceRequest := &RestartASingleInstanceRequest{
		DbInstanceId: util.PtrString(""),
	}
	err := MONGODB_CLIENT.RestartASingleInstance(restartASingleInstanceRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestartMultipleInstances(t *testing.T) {
	restartMultipleInstancesRequest := &RestartMultipleInstancesRequest{
		DbInstanceIds: []*string{},
	}
	err := MONGODB_CLIENT.RestartMultipleInstances(restartMultipleInstancesRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestartTheShardInstanceComponent(t *testing.T) {
	restartTheShardInstanceComponentRequest := &RestartTheShardInstanceComponentRequest{
		DbInstanceId: util.PtrString(""),
		NodeId:       util.PtrString(""),
	}
	err := MONGODB_CLIENT.RestartTheShardInstanceComponent(restartTheShardInstanceComponentRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestoreFromRecycleBin(t *testing.T) {
	restoreFromRecycleBinRequest := &RestoreFromRecycleBinRequest{
		DbInstanceIds: util.PtrString(""),
	}
	err := MONGODB_CLIENT.RestoreFromRecycleBin(restoreFromRecycleBinRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestoreTheDatabaseTableToANewInstance(t *testing.T) {
	restoreTheDatabaseTableToANewInstanceRequest := &RestoreTheDatabaseTableToANewInstanceRequest{
		SrcDbInstanceId:    util.PtrString(""),
		SrcRegion:          util.PtrString(""),
		RestoreTime:        util.PtrString(""),
		BackupId:           util.PtrString(""),
		TableRestore:       util.PtrBool(false),
		TableRestoreParams: []*TableRestoreItem{},
	}
	err := MONGODB_CLIENT.RestoreTheDatabaseTableToANewInstance(restoreTheDatabaseTableToANewInstanceRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_RestoreTheDatabaseTableToTheOriginalInstance(t *testing.T) {
	err := MONGODB_CLIENT.RestoreTheDatabaseTableToTheOriginalInstance()
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_ShutDownTheAuditLogService(t *testing.T) {
	shutDownTheAuditLogServiceRequest := &ShutDownTheAuditLogServiceRequest{
		InstanceId:   util.PtrString(""),
		Type:         util.PtrString(""),
		DbInstanceId: util.PtrString(""),
		MongodbType:  util.PtrString(""),
	}
	err := MONGODB_CLIENT.ShutDownTheAuditLogService(shutDownTheAuditLogServiceRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_StartServiceAfterBillingShutdown(t *testing.T) {
	startServiceAfterBillingShutdownRequest := &StartServiceAfterBillingShutdownRequest{
		DbInstanceId: util.PtrString(""),
	}
	err := MONGODB_CLIENT.StartServiceAfterBillingShutdown(startServiceAfterBillingShutdownRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateCustomParameterTemplate(t *testing.T) {
	Parameters := &Array{
		Name:               util.PtrString(""),
		Value:              util.PtrString(""),
		Uuid:               util.PtrString(""),
		InstanceName:       util.PtrString(""),
		InstanceId:         util.PtrString(""),
		InstanceUuid:       util.PtrString(""),
		Region:             util.PtrString(""),
		Zone:               util.PtrString(""),
		Status:             util.PtrString(""),
		CreateTime:         util.PtrString(""),
		ApplyTime:          util.PtrString(""),
		Deleted:            util.PtrBool(false),
		DefaultValue:       util.PtrString(""),
		Candidates:         util.PtrString(""),
		NeedRestart:        util.PtrBool(false),
		Modifiable:         util.PtrBool(false),
		DescriptionChinese: util.PtrString(""),
		DescriptionEnglish: util.PtrString(""),
	}
	updateCustomParameterTemplateRequest := &UpdateCustomParameterTemplateRequest{
		TemplateId:      util.PtrString(""),
		Name:            util.PtrString(""),
		ClusterType:     util.PtrString(""),
		EngineVersion:   util.PtrString(""),
		Description:     util.PtrString(""),
		Parameters:      Parameters,
		ParametersName:  util.PtrString(""),
		ParametersValue: util.PtrString(""),
	}
	err := MONGODB_CLIENT.UpdateCustomParameterTemplate(updateCustomParameterTemplateRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateTagBindingRelationship(t *testing.T) {
	updateTagBindingRelationshipRequest := &UpdateTagBindingRelationshipRequest{
		DbInstanceId: util.PtrString(""),
		Tags:         []*Tag{},
	}
	err := MONGODB_CLIENT.UpdateTagBindingRelationship(updateTagBindingRelationshipRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateUserPermissions(t *testing.T) {
	updateUserPermissionsRequest := &UpdateUserPermissionsRequest{
		InstanceId: util.PtrString(""),
		Name:       util.PtrString(""),
		Roles:      []*RoleInfo{},
	}
	err := MONGODB_CLIENT.UpdateUserPermissions(updateUserPermissionsRequest)
	ExpectEqual(t.Errorf, nil, err)
}
func TestClient_UpdateWhitelistGrouping(t *testing.T) {
	updateWhitelistGroupingRequest := &UpdateWhitelistGroupingRequest{
		InstanceId: util.PtrString(""),
		Uuid:       util.PtrString(""),
		Name:       util.PtrString(""),
		Ips:        []*string{},
	}
	result := &UpdateWhitelistGroupingResponse{}
	result, err := MONGODB_CLIENT.UpdateWhitelistGrouping(updateWhitelistGroupingRequest)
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
func TestClient_ViewUserDatabaseList(t *testing.T) {
	viewUserDatabaseListRequest := &ViewUserDatabaseListRequest{
		InstanceId: util.PtrString(""),
		Marker:     util.PtrString(""),
		MaxKeys:    util.PtrInt32(int32(0)),
	}
	result := &ViewUserDatabaseListResponse{}
	result, err := MONGODB_CLIENT.ViewUserDatabaseList(viewUserDatabaseListRequest)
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
func TestClient_ViewUserList(t *testing.T) {
	viewUserListRequest := &ViewUserListRequest{
		InstanceId: util.PtrString(""),
		Marker:     util.PtrString(""),
		MaxKeys:    util.PtrInt32(int32(0)),
	}
	result := &ViewUserListResponse{}
	result, err := MONGODB_CLIENT.ViewUserList(viewUserListRequest)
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
func TestClient_WhitelistAddition(t *testing.T) {
	whitelistAdditionRequest := &WhitelistAdditionRequest{
		DbInstanceId: util.PtrString(""),
		SecurityIps:  []*string{},
	}
	err := MONGODB_CLIENT.WhitelistAddition(whitelistAdditionRequest)
	ExpectEqual(t.Errorf, nil, err)
}
