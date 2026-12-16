package mongodb

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "mongodb." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_INSTANCE = "instance"

	CONSTANT_NODE = "node"

	CONSTANT_V1 = "v1"

	CONSTANT_BACKUP = "backup"

	CONSTANT_QUERY_ERROR_LOG_RECORDS = "queryErrorLogRecords"

	CONSTANT_FLAVOR = "flavor"

	CONSTANT_AVAILABLE_REGION_LIST = "availableRegionList"

	CONSTANT_BACKUP_POLICY = "backupPolicy"

	CONSTANT_PARAMETER_TEMPLATE = "parameterTemplate"

	CONSTANT_M__O_T_N_F_I_S = "m-OTNFIS"

	CONSTANT_LIST_SECURITY_GROUPS_IN_WHITELIST = "listSecurityGroupsInWhitelist"

	CONSTANT_AUDIT_LOGS = "auditLogs"

	CONSTANT_TAGS = "tags"

	CONSTANT_API = "api"

	CONSTANT_MONGO = "mongo"

	CONSTANT_SECURITY_IP_GROUP = "securityIpGroup"

	CONSTANT_RECOVER = "recover"

	CONSTANT_APPLY_RECORD = "applyRecord"

	CONSTANT_DELETE_PERMANENT = "deletePermanent"

	CONSTANT_ALLOCATE_NODE_PRIVATE_ACCESS = "allocateNodePrivateAccess"

	CONSTANT_GET_READONLY_NODES = "getReadonlyNodes"

	CONSTANT_LIST = "list"

	CONSTANT_LOG = "log"
)

// Client of mongodb service is a kind of BceClient, so derived from BceClient
type Client struct {
	*bce.BceClient
}

func NewClient(ak, sk, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAkSk(ak, sk, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{client}, nil
}

func getAddReadOnlyNodesToReplicaSetInstancesUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getAddShardSetInstanceComponentUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_NODE
}
func getApplyForInternalNetworkAccessToShardAndConfigServerComponentsUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ALLOCATE_NODE_PRIVATE_ACCESS
}
func getApplyParameterTemplatesToInstancesUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getBillingServiceSuspensionUri(DbInstanceId string) string {
	return bce.URI_PREFIX + Version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getBindUnbindTagsUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_TAGS
}
func getChangeAccountPasswordUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getChangeBackupNotesUri(version string, DbInstanceId string, BackupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_BACKUP + bce.URI_PREFIX + BackupId
}
func getChangeBackupStrategyUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_BACKUP_POLICY
}
func getChangeInstanceNameUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getChangeShardInstanceConfigurationUri(version string, DbInstanceId string, NodeId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_NODE + bce.URI_PREFIX + NodeId
}
func getChangeTheInstanceComponentNameOfTheShardSetUri(version string, DbInstanceId string, NodeId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_NODE + bce.URI_PREFIX + NodeId
}
func getChangeTheInstanceConfigurationOfTheReplicaSetUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getCheckTheWhitelistUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getCreateAReplicaSetInstanceUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getCreateBackupUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_BACKUP
}
func getCreateCustomParameterTemplateUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARAMETER_TEMPLATE
}
func getCreateShardSetInstanceUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getCreateUserUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getCreateUserDatabaseUri(version string, InstanceId string, Name string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getCreateWhitelistGroupingUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_API + bce.URI_PREFIX + CONSTANT_MONGO + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_SECURITY_IP_GROUP
}
func getDeleteBackupUri(version string, DbInstanceId string, BackupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_BACKUP + bce.URI_PREFIX + BackupId
}
func getDeleteCustomParameterTemplateUri(version string, TemplateId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARAMETER_TEMPLATE + bce.URI_PREFIX + TemplateId
}
func getDeleteUserUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getDeleteUserDatabaseUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getDeleteWhitelistGroupingUri(InstanceId string, Uuid string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_API + bce.URI_PREFIX + CONSTANT_MONGO + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_SECURITY_IP_GROUP + bce.URI_PREFIX + Uuid
}
func getEnableAuditLogServiceUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getGetReadOnlyNodeListUri(DbInstanceId string) string {
	return bce.URI_PREFIX + Version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_GET_READONLY_NODES
}
func getMasterSlaveSwitchingOfReplicaSetInstancesUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getMasterSlaveSwitchingOfShardInstanceComponentsUri(version string, DbInstanceId string, NodeId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_NODE + bce.URI_PREFIX + NodeId
}
func getMigrationOfAvailabilityZoneUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getMinorVersionUpgradeUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getModifySecurityGroupBindOrUnbindUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getObtainRecoverableTimeIntervalsUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getOpenOperationLogUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getPutASingleInstanceIntoTheRecycleBinUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getPutMultipleInstancesIntoTheRecycleBinUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getQueryAuditLogRecordsUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_AUDIT_LOGS
}
func getQueryBackupDetailsUri(version string, DbInstanceId string, BackupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_BACKUP + bce.URI_PREFIX + BackupId
}
func getQueryBackupListUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_BACKUP
}
func getQueryBackupStrategyUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_BACKUP_POLICY
}
func getQueryErrorLogsUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_QUERY_ERROR_LOG_RECORDS
}
func getQueryInstanceDetailsUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getQueryInstanceListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getQueryParameterTemplateApplicationRecordsUri(version string, TemplateId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARAMETER_TEMPLATE + bce.URI_PREFIX + TemplateId + bce.URI_PREFIX + CONSTANT_APPLY_RECORD
}
func getQueryParameterTemplateDetailsUri(version string, TemplateId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARAMETER_TEMPLATE + bce.URI_PREFIX + TemplateId
}
func getQueryParameterTemplateListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARAMETER_TEMPLATE + bce.URI_PREFIX + CONSTANT_LIST
}
func getQueryRegionUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_FLAVOR + bce.URI_PREFIX + CONSTANT_AVAILABLE_REGION_LIST
}
func getQueryTheListOfRunningLogsUri(version string, DbInstanceId string, MemberId string, Type string, StartTime string, EndTime string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_LOG
}
func getQueryTheSecurityGroupListInTheWhitelistUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_LIST_SECURITY_GROUPS_IN_WHITELIST
}
func getQueryTheWhitelistGroupingListUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_API + bce.URI_PREFIX + CONSTANT_MONGO + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_SECURITY_IP_GROUP
}
func getRemoveFromRecycleBinUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_DELETE_PERMANENT
}
func getRemoveFromWhitelistUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getRestartASingleInstanceUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getRestartMultipleInstancesUri(version string, DbInstanceIds array) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getRestartTheShardInstanceComponentUri(version string, DbInstanceId string, NodeId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId + bce.URI_PREFIX + CONSTANT_NODE + bce.URI_PREFIX + NodeId
}
func getRestoreFromRecycleBinUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_RECOVER
}
func getRestoreTheDatabaseTableToANewInstanceUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getRestoreTheDatabaseTableToTheOriginalInstanceUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_M__O_T_N_F_I_S
}
func getShutDownTheAuditLogServiceUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getStartServiceAfterBillingShutdownUri(DbInstanceId string) string {
	return bce.URI_PREFIX + Version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
func getUpdateCustomParameterTemplateUri(version string, TemplateId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARAMETER_TEMPLATE + bce.URI_PREFIX + TemplateId
}
func getUpdateTagBindingRelationshipUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_TAGS
}
func getUpdateUserPermissionsUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getUpdateWhitelistGroupingUri(InstanceId string, Uuid string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_API + bce.URI_PREFIX + CONSTANT_MONGO + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_SECURITY_IP_GROUP + bce.URI_PREFIX + Uuid
}
func getViewUserDatabaseListUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getViewUserListUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getWhitelistAdditionUri(version string, DbInstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + DbInstanceId
}
