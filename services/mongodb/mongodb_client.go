package mongodb

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const (
	VERSION_V1 = "v1"
)

// AddReadOnlyNodesToReplicaSetInstances
//
// PARAMS:
//   - request: the arguments to AddReadOnlyNodesToReplicaSetInstances
//
// RETURNS:
//   - AddReadOnlyNodesToReplicaSetInstancesResponse: The return type of the AddReadOnlyNodesToReplicaSetInstances interface.
//   - error: nil if success otherwise the specific error
func (c *Client) AddReadOnlyNodesToReplicaSetInstances(request *AddReadOnlyNodesToReplicaSetInstancesRequest) (*AddReadOnlyNodesToReplicaSetInstancesResponse, error) {
	result := &AddReadOnlyNodesToReplicaSetInstancesResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getAddReadOnlyNodesToReplicaSetInstancesUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("resize", "").
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// AddShardSetInstanceComponent
//
// PARAMS:
//   - request: the arguments to AddShardSetInstanceComponent
//
// RETURNS:
//   - AddShardSetInstanceComponentResponse: The return type of the AddShardSetInstanceComponent interface.
//   - error: nil if success otherwise the specific error
func (c *Client) AddShardSetInstanceComponent(request *AddShardSetInstanceComponentRequest) (*AddShardSetInstanceComponentResponse, error) {
	result := &AddShardSetInstanceComponentResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getAddShardSetInstanceComponentUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ApplyForInternalNetworkAccessToShardAndConfigServerComponents
//
// PARAMS:
//   - request: the arguments to ApplyForInternalNetworkAccessToShardAndConfigServerComponents
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ApplyForInternalNetworkAccessToShardAndConfigServerComponents(request *ApplyForInternalNetworkAccessToShardAndConfigServerComponentsRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getApplyForInternalNetworkAccessToShardAndConfigServerComponentsUri(util.StringValue(request.InstanceId))).
		WithQueryParam("allocateNodePrivateAccess", "").
		WithBody(request).
		Do()
}

// ApplyParameterTemplatesToInstances
//
// PARAMS:
//   - request: the arguments to ApplyParameterTemplatesToInstances
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ApplyParameterTemplatesToInstances(request *ApplyParameterTemplatesToInstancesRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getApplyParameterTemplatesToInstancesUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParam("applyParameterTemplate", "").
		WithBody(request).
		Do()
}

// BillingServiceSuspension
//
// PARAMS:
//   - request: the arguments to BillingServiceSuspension
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) BillingServiceSuspension(request *BillingServiceSuspensionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getBillingServiceSuspensionUri(util.StringValue(request.DbInstanceId))).
		WithQueryParam("stopService", "").
		Do()
}

// BindUnbindTags
//
// PARAMS:
//   - request: the arguments to BindUnbindTags
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) BindUnbindTags(request *BindUnbindTagsRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getBindUnbindTagsUri(VERSION_V1)).
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// ChangeAccountPassword
//
// PARAMS:
//   - request: the arguments to ChangeAccountPassword
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ChangeAccountPassword(request *ChangeAccountPasswordRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getChangeAccountPasswordUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("resetPassword", "").
		WithBody(request).
		Do()
}

// ChangeBackupNotes
//
// PARAMS:
//   - request: the arguments to ChangeBackupNotes
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ChangeBackupNotes(request *ChangeBackupNotesRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getChangeBackupNotesUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.BackupId))).
		WithBody(request).
		Do()
}

// ChangeBackupStrategy
//
// PARAMS:
//   - request: the arguments to ChangeBackupStrategy
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ChangeBackupStrategy(request *ChangeBackupStrategyRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getChangeBackupStrategyUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithBody(request).
		Do()
}

// ChangeInstanceName
//
// PARAMS:
//   - request: the arguments to ChangeInstanceName
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ChangeInstanceName(request *ChangeInstanceNameRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getChangeInstanceNameUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("modifyName", "").
		WithBody(request).
		Do()
}

// ChangeShardInstanceConfiguration
//
// PARAMS:
//   - request: the arguments to ChangeShardInstanceConfiguration
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ChangeShardInstanceConfiguration(request *ChangeShardInstanceConfigurationRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getChangeShardInstanceConfigurationUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.NodeId))).
		WithQueryParam("resize", "").
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		Do()
}

// ChangeTheInstanceComponentNameOfTheShardSet
//
// PARAMS:
//   - request: the arguments to ChangeTheInstanceComponentNameOfTheShardSet
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ChangeTheInstanceComponentNameOfTheShardSet(request *ChangeTheInstanceComponentNameOfTheShardSetRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getChangeTheInstanceComponentNameOfTheShardSetUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.NodeId))).
		WithQueryParam("modifyName", "").
		WithBody(request).
		Do()
}

// ChangeTheInstanceConfigurationOfTheReplicaSet
//
// PARAMS:
//   - request: the arguments to ChangeTheInstanceConfigurationOfTheReplicaSet
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ChangeTheInstanceConfigurationOfTheReplicaSet(request *ChangeTheInstanceConfigurationOfTheReplicaSetRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getChangeTheInstanceConfigurationOfTheReplicaSetUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("resize", "").
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		Do()
}

// CheckTheWhitelist
//
// PARAMS:
//   - request: the arguments to CheckTheWhitelist
//
// RETURNS:
//   - CheckTheWhitelistResponse: The return type of the CheckTheWhitelist interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CheckTheWhitelist(request *CheckTheWhitelistRequest) (*CheckTheWhitelistResponse, error) {
	result := &CheckTheWhitelistResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getCheckTheWhitelistUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("describeSecurityIps", "").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateAReplicaSetInstance
//
// PARAMS:
//   - request: the arguments to CreateAReplicaSetInstance
//
// RETURNS:
//   - CreateAReplicaSetInstanceResponse: The return type of the CreateAReplicaSetInstance interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateAReplicaSetInstance(request *CreateAReplicaSetInstanceRequest) (*CreateAReplicaSetInstanceResponse, error) {
	result := &CreateAReplicaSetInstanceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateAReplicaSetInstanceUri(VERSION_V1)).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateBackup
//
// PARAMS:
//   - request: the arguments to CreateBackup
//
// RETURNS:
//   - CreateBackupResponse: The return type of the CreateBackup interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateBackup(request *CreateBackupRequest) (*CreateBackupResponse, error) {
	result := &CreateBackupResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateBackupUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateCustomParameterTemplate
//
// PARAMS:
//   - request: the arguments to CreateCustomParameterTemplate
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) CreateCustomParameterTemplate(request *CreateCustomParameterTemplateRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateCustomParameterTemplateUri(VERSION_V1)).
		WithBody(request).
		Do()
}

// CreateShardSetInstance
//
// PARAMS:
//   - request: the arguments to CreateShardSetInstance
//
// RETURNS:
//   - CreateShardSetInstanceResponse: The return type of the CreateShardSetInstance interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateShardSetInstance(request *CreateShardSetInstanceRequest) (*CreateShardSetInstanceResponse, error) {
	result := &CreateShardSetInstanceResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateShardSetInstanceUri(VERSION_V1)).
		WithQueryParamFilter("clientToken", util.StringValue(request.ClientToken)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateUser
//
// PARAMS:
//   - request: the arguments to CreateUser
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) CreateUser(request *CreateUserRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getCreateUserUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParam("createUser", "").
		WithBody(request).
		Do()
}

// CreateUserDatabase
//
// PARAMS:
//   - request: the arguments to CreateUserDatabase
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) CreateUserDatabase(request *CreateUserDatabaseRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getCreateUserDatabaseUri(VERSION_V1, util.StringValue(request.InstanceId), util.StringValue(request.Name))).
		WithQueryParam("createDatabase", "").
		WithBody(request).
		Do()
}

// CreateWhitelistGrouping
//
// PARAMS:
//   - request: the arguments to CreateWhitelistGrouping
//
// RETURNS:
//   - CreateWhitelistGroupingResponse: The return type of the CreateWhitelistGrouping interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateWhitelistGrouping(request *CreateWhitelistGroupingRequest) (*CreateWhitelistGroupingResponse, error) {
	result := &CreateWhitelistGroupingResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateWhitelistGroupingUri(util.StringValue(request.InstanceId))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteBackup
//
// PARAMS:
//   - request: the arguments to DeleteBackup
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteBackup(request *DeleteBackupRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteBackupUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.BackupId))).
		Do()
}

// DeleteCustomParameterTemplate
//
// PARAMS:
//   - request: the arguments to DeleteCustomParameterTemplate
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteCustomParameterTemplate(request *DeleteCustomParameterTemplateRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteCustomParameterTemplateUri(VERSION_V1, util.StringValue(request.TemplateId))).
		Do()
}

// DeleteUser
//
// PARAMS:
//   - request: the arguments to DeleteUser
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteUser(request *DeleteUserRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getDeleteUserUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParam("dropUser", "").
		WithBody(request).
		Do()
}

// DeleteUserDatabase
//
// PARAMS:
//   - request: the arguments to DeleteUserDatabase
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DeleteUserDatabase(request *DeleteUserDatabaseRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getDeleteUserDatabaseUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParam("dropDatabase", "").
		WithBody(request).
		Do()
}

// DeleteWhitelistGrouping
//
// PARAMS:
//   - request: the arguments to DeleteWhitelistGrouping
//
// RETURNS:
//   - DeleteWhitelistGroupingResponse: The return type of the DeleteWhitelistGrouping interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DeleteWhitelistGrouping(request *DeleteWhitelistGroupingRequest) (*DeleteWhitelistGroupingResponse, error) {
	result := &DeleteWhitelistGroupingResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getDeleteWhitelistGroupingUri(util.StringValue(request.InstanceId), util.StringValue(request.Uuid))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// EnableAuditLogService
//
// PARAMS:
//   - request: the arguments to EnableAuditLogService
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) EnableAuditLogService(request *EnableAuditLogServiceRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getEnableAuditLogServiceUri(util.StringValue(request.InstanceId))).
		WithQueryParam("startLogging", "").
		WithQueryParamFilter("type", util.StringValue(request.Type)).
		WithBody(request).
		Do()
}

// GetReadOnlyNodeList
//
// PARAMS:
//   - request: the arguments to GetReadOnlyNodeList
//
// RETURNS:
//   - GetReadOnlyNodeListResponse: The return type of the GetReadOnlyNodeList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetReadOnlyNodeList(request *GetReadOnlyNodeListRequest) (*GetReadOnlyNodeListResponse, error) {
	result := &GetReadOnlyNodeListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getGetReadOnlyNodeListUri(util.StringValue(request.DbInstanceId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// MasterSlaveSwitchingOfReplicaSetInstances
//
// PARAMS:
//   - request: the arguments to MasterSlaveSwitchingOfReplicaSetInstances
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) MasterSlaveSwitchingOfReplicaSetInstances(request *MasterSlaveSwitchingOfReplicaSetInstancesRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getMasterSlaveSwitchingOfReplicaSetInstancesUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("switchHA", "").
		Do()
}

// MasterSlaveSwitchingOfShardInstanceComponents
//
// PARAMS:
//   - request: the arguments to MasterSlaveSwitchingOfShardInstanceComponents
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) MasterSlaveSwitchingOfShardInstanceComponents(request *MasterSlaveSwitchingOfShardInstanceComponentsRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getMasterSlaveSwitchingOfShardInstanceComponentsUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.NodeId))).
		WithQueryParam("switchHA", "").
		Do()
}

// MigrationOfAvailabilityZone
//
// PARAMS:
//   - request: the arguments to MigrationOfAvailabilityZone
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) MigrationOfAvailabilityZone(request *MigrationOfAvailabilityZoneRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getMigrationOfAvailabilityZoneUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("migrateAzone", "").
		WithBody(request).
		Do()
}

// MinorVersionUpgrade
//
// PARAMS:
//   - request: the arguments to MinorVersionUpgrade
//
// RETURNS:
//   - MinorVersionUpgradeResponse: The return type of the MinorVersionUpgrade interface.
//   - error: nil if success otherwise the specific error
func (c *Client) MinorVersionUpgrade(request *MinorVersionUpgradeRequest) (*MinorVersionUpgradeResponse, error) {
	result := &MinorVersionUpgradeResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getMinorVersionUpgradeUri(util.StringValue(request.InstanceId))).
		WithQueryParam("upgradeMinorEngineVersion", "").
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ModifySecurityGroupBindOrUnbind
//
// PARAMS:
//   - request: the arguments to ModifySecurityGroupBindOrUnbind
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ModifySecurityGroupBindOrUnbind(request *ModifySecurityGroupBindOrUnbindRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getModifySecurityGroupBindOrUnbindUri(util.StringValue(request.InstanceId))).
		WithQueryParam("modifySecurityGroup", "").
		WithBody(request).
		Do()
}

// ObtainRecoverableTimeIntervals
//
// PARAMS:
//   - request: the arguments to ObtainRecoverableTimeIntervals
//
// RETURNS:
//   - ObtainRecoverableTimeIntervalsResponse: The return type of the ObtainRecoverableTimeIntervals interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ObtainRecoverableTimeIntervals(request *ObtainRecoverableTimeIntervalsRequest) (*ObtainRecoverableTimeIntervalsResponse, error) {
	result := &ObtainRecoverableTimeIntervalsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getObtainRecoverableTimeIntervalsUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("getRecovableTimeRange", "").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// OpenOperationLog
//
// PARAMS:
//   - request: the arguments to OpenOperationLog
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) OpenOperationLog(request *OpenOperationLogRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getOpenOperationLogUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("startLogging", "").
		WithBody(request).
		Do()
}

// PutASingleInstanceIntoTheRecycleBin
//
// PARAMS:
//   - request: the arguments to PutASingleInstanceIntoTheRecycleBin
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) PutASingleInstanceIntoTheRecycleBin(request *PutASingleInstanceIntoTheRecycleBinRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getPutASingleInstanceIntoTheRecycleBinUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		Do()
}

// PutMultipleInstancesIntoTheRecycleBin
//
// PARAMS:
//   - request: the arguments to PutMultipleInstancesIntoTheRecycleBin
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) PutMultipleInstancesIntoTheRecycleBin(request *PutMultipleInstancesIntoTheRecycleBinRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.DELETE).
		WithURL(getPutMultipleInstancesIntoTheRecycleBinUri(VERSION_V1)).
		WithQueryParamFilter("dbInstanceIds", util.StringValue(request.DbInstanceIds)).
		Do()
}

// QueryAuditLogRecords
//
// PARAMS:
//   - request: the arguments to QueryAuditLogRecords
//
// RETURNS:
//   - QueryAuditLogRecordsResponse: The return type of the QueryAuditLogRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryAuditLogRecords(request *QueryAuditLogRecordsRequest) (*QueryAuditLogRecordsResponse, error) {
	result := &QueryAuditLogRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryAuditLogRecordsUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParamFilter("startTime", util.StringValue(request.StartTime)).
		WithQueryParamFilter("endTime", util.StringValue(request.EndTime)).
		WithQueryParamFilter("limit", util.StringValue(request.Limit)).
		WithQueryParamFilter("opType", util.StringValue(request.OpType)).
		WithQueryParamFilter("database", util.StringValue(request.Database)).
		WithQueryParamFilter("collection", util.StringValue(request.Collection)).
		WithQueryParamFilter("user", util.StringValue(request.User)).
		WithQueryParamFilter("remoteIp", util.StringValue(request.RemoteIp)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryBackupDetails
//
// PARAMS:
//   - request: the arguments to QueryBackupDetails
//
// RETURNS:
//   - QueryBackupDetailsResponse: The return type of the QueryBackupDetails interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryBackupDetails(request *QueryBackupDetailsRequest) (*QueryBackupDetailsResponse, error) {
	result := &QueryBackupDetailsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryBackupDetailsUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.BackupId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryBackupList
//
// PARAMS:
//   - request: the arguments to QueryBackupList
//
// RETURNS:
//   - QueryBackupListResponse: The return type of the QueryBackupList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryBackupList(request *QueryBackupListRequest) (*QueryBackupListResponse, error) {
	result := &QueryBackupListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryBackupListUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryBackupStrategy
//
// PARAMS:
//   - request: the arguments to QueryBackupStrategy
//
// RETURNS:
//   - QueryBackupStrategyResponse: The return type of the QueryBackupStrategy interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryBackupStrategy(request *QueryBackupStrategyRequest) (*QueryBackupStrategyResponse, error) {
	result := &QueryBackupStrategyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryBackupStrategyUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryErrorLogs
//
// PARAMS:
//   - request: the arguments to QueryErrorLogs
//
// RETURNS:
//   - QueryErrorLogsResponse: The return type of the QueryErrorLogs interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryErrorLogs(request *QueryErrorLogsRequest) (*QueryErrorLogsResponse, error) {
	result := &QueryErrorLogsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryErrorLogsUri(util.StringValue(request.InstanceId))).
		WithQueryParam("queryErrorLogRecords", "").
		WithQueryParamFilter("queryErrorLogRecords", util.StringValue(request.QueryErrorLogRecords)).
		WithQueryParamFilter("memberId", util.StringValue(request.MemberId)).
		WithQueryParamFilter("startTime", util.StringValue(request.StartTime)).
		WithQueryParamFilter("endTime", util.StringValue(request.EndTime)).
		WithQueryParamFilter("limit", util.Int32Value(request.Limit)).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryInstanceDetails
//
// PARAMS:
//   - request: the arguments to QueryInstanceDetails
//
// RETURNS:
//   - QueryInstanceDetailsResponse: The return type of the QueryInstanceDetails interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryInstanceDetails(request *QueryInstanceDetailsRequest) (*QueryInstanceDetailsResponse, error) {
	result := &QueryInstanceDetailsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryInstanceDetailsUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryInstanceList
//
// PARAMS:
//   - request: the arguments to QueryInstanceList
//
// RETURNS:
//   - QueryInstanceListResponse: The return type of the QueryInstanceList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryInstanceList(request *QueryInstanceListRequest) (*QueryInstanceListResponse, error) {
	result := &QueryInstanceListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryInstanceListUri(VERSION_V1)).
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithQueryParamFilter("engineVersion", util.StringValue(request.EngineVersion)).
		WithQueryParamFilter("storageEngine", util.StringValue(request.StorageEngine)).
		WithQueryParamFilter("dbInstanceType", util.StringValue(request.DbInstanceType)).
		WithQueryParamFilter("ip", util.StringValue(request.Ip)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryParameterTemplateApplicationRecords
//
// PARAMS:
//   - request: the arguments to QueryParameterTemplateApplicationRecords
//
// RETURNS:
//   - QueryParameterTemplateApplicationRecordsResponse: The return type of the QueryParameterTemplateApplicationRecords interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryParameterTemplateApplicationRecords(request *QueryParameterTemplateApplicationRecordsRequest) (*QueryParameterTemplateApplicationRecordsResponse, error) {
	result := &QueryParameterTemplateApplicationRecordsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryParameterTemplateApplicationRecordsUri(VERSION_V1, util.StringValue(request.TemplateId))).
		WithQueryParamFilter("pageNo", util.Int32Value(request.PageNo)).
		WithQueryParamFilter("pageSize", util.Int32Value(request.PageSize)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryParameterTemplateDetails
//
// PARAMS:
//   - request: the arguments to QueryParameterTemplateDetails
//
// RETURNS:
//   - QueryParameterTemplateDetailsResponse: The return type of the QueryParameterTemplateDetails interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryParameterTemplateDetails(request *QueryParameterTemplateDetailsRequest) (*QueryParameterTemplateDetailsResponse, error) {
	result := &QueryParameterTemplateDetailsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryParameterTemplateDetailsUri(VERSION_V1, util.StringValue(request.TemplateId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryParameterTemplateList
//
// PARAMS:
//   - request: the arguments to QueryParameterTemplateList
//
// RETURNS:
//   - QueryParameterTemplateListResponse: The return type of the QueryParameterTemplateList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryParameterTemplateList(request *QueryParameterTemplateListRequest) (*QueryParameterTemplateListResponse, error) {
	result := &QueryParameterTemplateListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryParameterTemplateListUri(VERSION_V1)).
		WithQueryParamFilter("type", util.StringValue(request.Type)).
		WithQueryParamFilter("clusterType", util.StringValue(request.ClusterType)).
		WithQueryParamFilter("engineVersion", util.StringValue(request.EngineVersion)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryRegion
//
// PARAMS:
//   - request: the arguments to QueryRegion
//
// RETURNS:
//   - QueryRegionResponse: The return type of the QueryRegion interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryRegion() (*QueryRegionResponse, error) {
	result := &QueryRegionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryRegionUri(VERSION_V1)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryTheListOfRunningLogs
//
// PARAMS:
//   - request: the arguments to QueryTheListOfRunningLogs
//
// RETURNS:
//   - QueryTheListOfRunningLogsResponse: The return type of the QueryTheListOfRunningLogs interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryTheListOfRunningLogs(request *QueryTheListOfRunningLogsRequest) (*QueryTheListOfRunningLogsResponse, error) {
	result := &QueryTheListOfRunningLogsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryTheListOfRunningLogsUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.MemberId), util.StringValue(request.Type), util.StringValue(request.StartTime), util.StringValue(request.EndTime))).
		WithQueryParam("listLogFiles", "").
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryTheSecurityGroupListInTheWhitelist
//
// PARAMS:
//   - request: the arguments to QueryTheSecurityGroupListInTheWhitelist
//
// RETURNS:
//   - QueryTheSecurityGroupListInTheWhitelistResponse: The return type of the QueryTheSecurityGroupListInTheWhitelist interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryTheSecurityGroupListInTheWhitelist(request *QueryTheSecurityGroupListInTheWhitelistRequest) (*QueryTheSecurityGroupListInTheWhitelistResponse, error) {
	result := &QueryTheSecurityGroupListInTheWhitelistResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryTheSecurityGroupListInTheWhitelistUri(util.StringValue(request.InstanceId))).
		WithQueryParam("listSecurityGroupsInWhitelist", "").
		WithQueryParamFilter("listSecurityGroupsInWhitelist", util.StringValue(request.ListSecurityGroupsInWhitelist)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// QueryTheWhitelistGroupingList
//
// PARAMS:
//   - request: the arguments to QueryTheWhitelistGroupingList
//
// RETURNS:
//   - QueryTheWhitelistGroupingListResponse: The return type of the QueryTheWhitelistGroupingList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) QueryTheWhitelistGroupingList(request *QueryTheWhitelistGroupingListRequest) (*QueryTheWhitelistGroupingListResponse, error) {
	result := &QueryTheWhitelistGroupingListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getQueryTheWhitelistGroupingListUri(util.StringValue(request.InstanceId))).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// RemoveFromRecycleBin
//
// PARAMS:
//   - request: the arguments to RemoveFromRecycleBin
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RemoveFromRecycleBin(request *RemoveFromRecycleBinRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getRemoveFromRecycleBinUri(VERSION_V1)).
		WithQueryParamFilter("dbInstanceIds", util.StringValue(request.DbInstanceIds)).
		Do()
}

// RemoveFromWhitelist
//
// PARAMS:
//   - request: the arguments to RemoveFromWhitelist
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RemoveFromWhitelist(request *RemoveFromWhitelistRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getRemoveFromWhitelistUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("deleteSecurityIps", "").
		WithBody(request).
		Do()
}

// RestartASingleInstance
//
// PARAMS:
//   - request: the arguments to RestartASingleInstance
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RestartASingleInstance(request *RestartASingleInstanceRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getRestartASingleInstanceUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("restart", "").
		Do()
}

// RestartMultipleInstances
//
// PARAMS:
//   - request: the arguments to RestartMultipleInstances
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RestartMultipleInstances(request *RestartMultipleInstancesRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getRestartMultipleInstancesUri(VERSION_V1)).
		WithQueryParam("restart", "").
		Do()
}

// RestartTheShardInstanceComponent
//
// PARAMS:
//   - request: the arguments to RestartTheShardInstanceComponent
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RestartTheShardInstanceComponent(request *RestartTheShardInstanceComponentRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getRestartTheShardInstanceComponentUri(VERSION_V1, util.StringValue(request.DbInstanceId), util.StringValue(request.NodeId))).
		WithQueryParam("restart", "").
		Do()
}

// RestoreFromRecycleBin
//
// PARAMS:
//   - request: the arguments to RestoreFromRecycleBin
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RestoreFromRecycleBin(request *RestoreFromRecycleBinRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getRestoreFromRecycleBinUri(VERSION_V1)).
		WithQueryParamFilter("dbInstanceIds", util.StringValue(request.DbInstanceIds)).
		Do()
}

// RestoreTheDatabaseTableToANewInstance
//
// PARAMS:
//   - request: the arguments to RestoreTheDatabaseTableToANewInstance
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RestoreTheDatabaseTableToANewInstance(request *RestoreTheDatabaseTableToANewInstanceRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getRestoreTheDatabaseTableToANewInstanceUri()).
		WithQueryParamFilter("from", "api").
		WithBody(request).
		Do()
}

// RestoreTheDatabaseTableToTheOriginalInstance
//
// PARAMS:
//   - request: the arguments to RestoreTheDatabaseTableToTheOriginalInstance
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) RestoreTheDatabaseTableToTheOriginalInstance() error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getRestoreTheDatabaseTableToTheOriginalInstanceUri()).
		WithQueryParam("restoreToSrc", "").
		Do()
}

// ShutDownTheAuditLogService
//
// PARAMS:
//   - request: the arguments to ShutDownTheAuditLogService
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ShutDownTheAuditLogService(request *ShutDownTheAuditLogServiceRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getShutDownTheAuditLogServiceUri(util.StringValue(request.InstanceId))).
		WithQueryParam("stopLogging", "").
		WithQueryParamFilter("type", util.StringValue(request.Type)).
		WithBody(request).
		Do()
}

// StartServiceAfterBillingShutdown
//
// PARAMS:
//   - request: the arguments to StartServiceAfterBillingShutdown
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) StartServiceAfterBillingShutdown(request *StartServiceAfterBillingShutdownRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getStartServiceAfterBillingShutdownUri(util.StringValue(request.DbInstanceId))).
		WithQueryParam("startService", "").
		Do()
}

// UpdateCustomParameterTemplate
//
// PARAMS:
//   - request: the arguments to UpdateCustomParameterTemplate
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateCustomParameterTemplate(request *UpdateCustomParameterTemplateRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateCustomParameterTemplateUri(VERSION_V1, util.StringValue(request.TemplateId))).
		WithBody(request).
		Do()
}

// UpdateTagBindingRelationship
//
// PARAMS:
//   - request: the arguments to UpdateTagBindingRelationship
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateTagBindingRelationship(request *UpdateTagBindingRelationshipRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateTagBindingRelationshipUri(VERSION_V1)).
		WithBody(request).
		Do()
}

// UpdateUserPermissions
//
// PARAMS:
//   - request: the arguments to UpdateUserPermissions
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) UpdateUserPermissions(request *UpdateUserPermissionsRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateUserPermissionsUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParam("updateRole", "").
		WithBody(request).
		Do()
}

// UpdateWhitelistGrouping
//
// PARAMS:
//   - request: the arguments to UpdateWhitelistGrouping
//
// RETURNS:
//   - UpdateWhitelistGroupingResponse: The return type of the UpdateWhitelistGrouping interface.
//   - error: nil if success otherwise the specific error
func (c *Client) UpdateWhitelistGrouping(request *UpdateWhitelistGroupingRequest) (*UpdateWhitelistGroupingResponse, error) {
	result := &UpdateWhitelistGroupingResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getUpdateWhitelistGroupingUri(util.StringValue(request.InstanceId), util.StringValue(request.Uuid))).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ViewUserDatabaseList
//
// PARAMS:
//   - request: the arguments to ViewUserDatabaseList
//
// RETURNS:
//   - ViewUserDatabaseListResponse: The return type of the ViewUserDatabaseList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ViewUserDatabaseList(request *ViewUserDatabaseListRequest) (*ViewUserDatabaseListResponse, error) {
	result := &ViewUserDatabaseListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getViewUserDatabaseListUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParam("listDatabases", "").
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ViewUserList
//
// PARAMS:
//   - request: the arguments to ViewUserList
//
// RETURNS:
//   - ViewUserListResponse: The return type of the ViewUserList interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ViewUserList(request *ViewUserListRequest) (*ViewUserListResponse, error) {
	result := &ViewUserListResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.GET).
		WithURL(getViewUserListUri(VERSION_V1, util.StringValue(request.InstanceId))).
		WithQueryParam("listUsers", "").
		WithQueryParamFilter("marker", util.StringValue(request.Marker)).
		WithQueryParamFilter("maxKeys", util.Int32Value(request.MaxKeys)).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// WhitelistAddition
//
// PARAMS:
//   - request: the arguments to WhitelistAddition
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) WhitelistAddition(request *WhitelistAdditionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.PUT).
		WithURL(getWhitelistAdditionUri(VERSION_V1, util.StringValue(request.DbInstanceId))).
		WithQueryParam("addSecurityIps", "").
		WithBody(request).
		Do()
}
