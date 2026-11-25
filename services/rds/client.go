package rds

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "rds." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_INSTANCE = "instance"

	CONSTANT_ACCOUNT = "account"

	CONSTANT_RDS = "rds"

	CONSTANT_GROUP = "group"

	CONSTANT_BACKUP = "backup"

	CONSTANT_PORT = "port"

	CONSTANT_SUBNET = "subnet"

	CONSTANT_V1 = "v1"

	CONSTANT_TASK = "task"

	CONSTANT_PARA_TEMPLATE = "paraTemplate"

	CONSTANT_ROGROUP = "rogroup"

	CONSTANT_JOIN = "join"

	CONSTANT_SSL = "ssl"

	CONSTANT_STATIC = "static"

	CONSTANT_CA = "ca"

	CONSTANT_AUTO_RESIZE_CONFIG = "autoResizeConfig"

	CONSTANT_ZONE = "zone"

	CONSTANT_LEAVE = "leave"

	CONSTANT_PARAMETER = "parameter"

	CONSTANT_HISTORY = "history"

	CONSTANT_CHECK_VERSION = "checkVersion"

	CONSTANT_SECURITY_IP = "securityIp"

	CONSTANT_BATCHJOIN = "batchjoin"

	CONSTANT_MAINTAINTIME = "maintaintime"

	CONSTANT_RECYCLER = "recycler"

	CONSTANT_LIST = "list"

	CONSTANT_FORCE_CHANGE = "forceChange"

	CONSTANT_V2 = "v2"

	CONSTANT_TABLE_LEVEL = "tableLevel"

	CONSTANT_CREATE = "create"

	CONSTANT_DISK_AUTO_RESIZE = "diskAutoResize"

	CONSTANT_CONFIG = "config"

	CONSTANT_ORDER = "order"

	CONSTANT_PROBE = "probe"

	CONSTANT_CHECK_PING = "checkPing"

	CONSTANT_SLOWLOGS = "slowlogs"

	CONSTANT_LOG_LIST = "logList"

	CONSTANT_RECOVER = "recover"

	CONSTANT_NAME = "name"

	CONSTANT_UPDATE_PUBLICLY_ACCESSIBLE = "updatePubliclyAccessible"

	CONSTANT_DTS_SOURCE_CHECK = "dtsSourceCheck"

	CONSTANT_CHECK_DATA = "checkData"

	CONSTANT_DATABASES = "databases"

	CONSTANT_AUTO_EXPANSION = "autoExpansion"

	CONSTANT_CHECK_GTID = "checkGtid"

	CONSTANT_UPDATE_DESC = "update_desc"

	CONSTANT_STATUS = "status"

	CONSTANT_BINLOGS = "binlogs"

	CONSTANT_TEMPLATE = "template"

	CONSTANT_DETAIL = "detail"

	CONSTANT_DESC = "desc"

	CONSTANT_RENEW = "renew"

	CONSTANT_PASSWORD = "password"

	CONSTANT_DUPLICATE = "duplicate"

	CONSTANT_TAGS = "tags"

	CONSTANT_RELOAD = "reload"

	CONSTANT_RECOVERY_TO_SOURCE_INSTANCE_BY_SNAPSHOT = "recoveryToSourceInstanceBySnapshot"

	CONSTANT_MAJOR_VERSION = "majorVersion"

	CONSTANT_PRE_CHECK = "preCheck"

	CONSTANT_UPDATE_ENDPOINT = "updateEndpoint"

	CONSTANT_PG = "pg"

	CONSTANT_PRIVILEGES = "privileges"

	CONSTANT_RECOVERY_TO_SOURCE_INSTANCE_BY_DATETIME = "recoveryToSourceInstanceByDatetime"

	CONSTANT_UPGRADE_MINOR_VERSION_LIST = "upgradeMinorVersionList"

	CONSTANT_TARGET = "target"

	CONSTANT_REGION = "region"

	CONSTANT_REMARK = "remark"

	CONSTANT_DOWNLOAD = "download"

	CONSTANT_MAJOR_VERSION_LIST = "majorVersionList"

	CONSTANT_ERRORLOGS = "errorlogs"
)

// Client of rds service is a kind of BceClient, so derived from BceClient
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

func getAddAccountApiAtTableGranularityUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + CONSTANT_TABLE_LEVEL + bce.URI_PREFIX + CONSTANT_CREATE
}
func getBatchConfigurationOfInstancesUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getBatchJoinTheHotActiveInstanceGroupUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + CONSTANT_BATCHJOIN
}
func getBindingTagsUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_TAGS
}
func getChangeAccountPasswordUri(version string, InstanceId string, AccountName string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + AccountName + bce.URI_PREFIX + CONSTANT_PASSWORD
}
func getChangeOfMainRoleUri(version string, GroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getChangeTheNameOfTheHotActiveInstanceGroupUri(version string, GroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId + bce.URI_PREFIX + CONSTANT_NAME
}
func getCheckTheWhitelistUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_SECURITY_IP
}
func getClusterStatusCheckUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_STATUS
}
func getCopyParameterTemplateUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARA_TEMPLATE + bce.URI_PREFIX + CONSTANT_DUPLICATE + bce.URI_PREFIX + CONSTANT_TEMPLATE
}
func getCreateADatabaseUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_DATABASES
}
func getCreateAPrimaryInstanceUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getCreateAProxyInstanceUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getCreateAccountUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT
}
func getCreateInstanceGroupUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP
}
func getCreateReadOnlyGroupUri(version string, SourceAppId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP
}
func getCreateReadOnlyInstanceUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getDeleteASingleInstanceUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_RECYCLER + bce.URI_PREFIX + InstanceId
}
func getDeleteAccountUri(version string, InstanceId string, AccountName string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + AccountName
}
func getDeleteHotActiveInstanceGroupUri(version string, GroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId
}
func getDeleteReadOnlyGroupUri(version string, SourceAppId string, RoGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + RoGroupId
}
func getDeleteTheDatabaseUri(version string, InstanceId string, DbName string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_DATABASES + bce.URI_PREFIX + DbName
}
func getDeleteTheSpecifiedBackupSetUri(version string, InstanceId string, SnapshotId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_BACKUP + bce.URI_PREFIX + SnapshotId
}
func getDialTestInterfaceUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_PROBE
}
func getDoesTheInstanceSupportEnablingAutomaticExpansionUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_AUTO_EXPANSION
}
func getErrorLogListUri(version string, InstanceId string, Datetime string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ERRORLOGS + bce.URI_PREFIX + CONSTANT_LOG_LIST + bce.URI_PREFIX + Datetime
}
func getExampleGroupListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP
}
func getExitTheHotActiveInstanceGroupUri(version string, GroupId string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getForceSwitchingOfHotActiveInstanceGroupsUri(version string, GroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId + bce.URI_PREFIX + CONSTANT_FORCE_CHANGE
}
func getGetInstanceLargeVersionListApiUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_MAJOR_VERSION_LIST
}
func getGetOrderStatusUri(version string, OrderId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_ORDER + bce.URI_PREFIX + OrderId
}
func getGetParameterTemplateDetailsUri(version string, TemplateId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARA_TEMPLATE + bce.URI_PREFIX + CONSTANT_TEMPLATE + bce.URI_PREFIX + CONSTANT_DETAIL + bce.URI_PREFIX + TemplateId
}
func getGetParameterTemplateListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_PARA_TEMPLATE
}
func getGetPgLogDetailsUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_PG + bce.URI_PREFIX + CONSTANT_DOWNLOAD
}
func getGetPgLogListUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_PG + bce.URI_PREFIX + CONSTANT_LIST
}
func getGetSubnetListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_SUBNET
}
func getGetTheListOfAvailableZonesUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ZONE
}
func getHotActiveInstanceGroupStrongCuttingUri(version string, GroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId + bce.URI_PREFIX + CONSTANT_FORCE_CHANGE
}
func getInitiateAMajorVersionUpgradeApiUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getInstanceEnablesAutomaticRenewalUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getInstanceGroupDetailsUri(version string, GroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId
}
func getInstanceGroupPreCheckDataCheckUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + CONSTANT_CHECK_DATA
}
func getInstanceGroupPreCheckGtidCheckUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + CONSTANT_CHECK_GTID
}
func getInstanceGroupPreCheckInstanceConnectivityCheckUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + CONSTANT_CHECK_PING
}
func getInstanceStartupUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_RECYCLER + bce.URI_PREFIX + CONSTANT_RECOVER
}
func getInstanceUpgradeMiniVersionUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getJoinAnInstanceGroupUri(version string, GroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + GroupId + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getListAssociatedReadOnlyGroupsUri(version string, SourceAppId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + CONSTANT_LIST
}
func getManuallyInitiateFullPhysicalBackupUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_BACKUP
}
func getMinorVersionPreCheckUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_GROUP + bce.URI_PREFIX + CONSTANT_CHECK_VERSION
}
func getModifyAccountNotesUri(version string, InstanceId string, AccountName string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + AccountName + bce.URI_PREFIX + CONSTANT_DESC
}
func getModifyAccountPermissionsUri(version string, InstanceId string, AccountName string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + AccountName + bce.URI_PREFIX + CONSTANT_PRIVILEGES
}
func getModifyBackupStrategyUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getModifyConfigurationParametersUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_PARAMETER
}
func getModifyConnectionInformationUri(version string, SourceAppId string, RoGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + RoGroupId + bce.URI_PREFIX + CONSTANT_UPDATE_ENDPOINT
}
func getModifyDatabasePortUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_PORT
}
func getModifyDescriptionInformationUri(version string, InstanceId string, DbName string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_DATABASES + bce.URI_PREFIX + DbName + bce.URI_PREFIX + CONSTANT_REMARK
}
func getObtainBinlogInformationUri(version string, InstanceId string, LogId string, DownloadValidTimeInSec string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_BINLOGS + bce.URI_PREFIX + LogId + bce.URI_PREFIX + DownloadValidTimeInSec
}
func getObtainSslEncryptionCertificateUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_SSL + bce.URI_PREFIX + CONSTANT_STATIC + bce.URI_PREFIX + CONSTANT_CA
}
func getObtainSslEncryptionInformationUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_SSL + bce.URI_PREFIX + InstanceId
}
func getPreCheckApiForMajorVersionUpgradeUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_MAJOR_VERSION + bce.URI_PREFIX + CONSTANT_PRE_CHECK
}
func getQueryAccountDetailsUri(version string, InstanceId string, AccountName string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + AccountName
}
func getQueryAccountListUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT
}
func getQueryAndModifyHistoryUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_PARAMETER + bce.URI_PREFIX + CONSTANT_HISTORY
}
func getQueryBackupDetailsUri(version string, InstanceId string, BackupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_BACKUP + bce.URI_PREFIX + BackupId
}
func getQueryBackupListUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_BACKUP
}
func getQueryInstanceListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getQueryParameterListUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_PARAMETER
}
func getQueryReadOnlyGroupDetailsUri(version string, SourceAppId string, RoGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + CONSTANT_DETAIL + bce.URI_PREFIX + RoGroupId
}
func getQuerySubnetListUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_SUBNET
}
func getQueryTaskListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_TASK
}
func getQueryTheDetailsOfTheSpecifiedInstanceUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getQueryTheListOfAvailableZonesUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_ZONE
}
func getQueryTheListOfRecycleBinInstancesUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_RECYCLER + bce.URI_PREFIX + CONSTANT_LIST
}
func getReadOnlyGroupReLoadBalancingUri(version string, SourceAppId string, RoGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + RoGroupId + bce.URI_PREFIX + CONSTANT_RELOAD
}
func getReadOnlyInstanceAddedToReadOnlyGroupUri(version string, SourceAppId string, RoGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + RoGroupId + bce.URI_PREFIX + CONSTANT_JOIN
}
func getReadOnlyInstanceLeavesReadOnlyGroupUri(version string, SourceAppId string, RoGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + RoGroupId + bce.URI_PREFIX + CONSTANT_LEAVE
}
func getReleaseInstanceUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE
}
func getRenewalExampleUri() string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_RENEW
}
func getRestartTheInstanceUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getRestoreLibraryTablesBasedOnBackupSetsUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_RECOVERY_TO_SOURCE_INSTANCE_BY_SNAPSHOT
}
func getRestoreTheDatabaseTableByTimePointUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_RECOVERY_TO_SOURCE_INSTANCE_BY_DATETIME
}
func getRetrieveDatabaseListUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_DATABASES
}
func getRetrieveInstanceAutoScalingConfigUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_AUTO_RESIZE_CONFIG
}
func getRetrieveTheBinlogListUri(version string, InstanceId string, Datetime string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_BINLOGS + bce.URI_PREFIX + Datetime
}
func getSetEncryptionPolicyApiUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getSlowLogListUri(version string, InstanceId string, Datetime string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_SLOWLOGS + bce.URI_PREFIX + CONSTANT_LOG_LIST + bce.URI_PREFIX + Datetime
}
func getTableGranularityQueryUserDetailsApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + CONSTANT_TABLE_LEVEL + bce.URI_PREFIX + CONSTANT_DETAIL
}
func getTableGranularityQueryUserListApiUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + CONSTANT_TABLE_LEVEL + bce.URI_PREFIX + CONSTANT_LIST
}
func getTableGranularityUpdateUserDescriptionApiUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + CONSTANT_ACCOUNT + bce.URI_PREFIX + CONSTANT_TABLE_LEVEL + bce.URI_PREFIX + CONSTANT_UPDATE_DESC
}
func getTargetRegionMappingListApiUri(InstanceId string) string {
	return bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_BACKUP + bce.URI_PREFIX + CONSTANT_TARGET + bce.URI_PREFIX + CONSTANT_REGION
}
func getTransformationExampleUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getTurnOnOrOffThePublicNetworkUri(version string, SourceAppId string, RoGroupId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + SourceAppId + bce.URI_PREFIX + CONSTANT_ROGROUP + bce.URI_PREFIX + RoGroupId + bce.URI_PREFIX + CONSTANT_UPDATE_PUBLICLY_ACCESSIBLE
}
func getUpdateAutomaticStorageExpansionConfigurationUri(version string, InstanceId string, Action string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_DISK_AUTO_RESIZE + bce.URI_PREFIX + CONSTANT_CONFIG + bce.URI_PREFIX + Action
}
func getUpdateInstanceConnectionInformationUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getUpdateInstanceNameUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getUpdateInstancePublicNetworkAccessStatusUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getUpdateInstanceSynchronizationModeUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId
}
func getUpdateTimeWindowUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_MAINTAINTIME
}
func getUpdateWhitelistUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_SECURITY_IP
}
func getVersionUpgradeMigrationEvaluationApiUri(version string, InstanceId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_DTS_SOURCE_CHECK
}
func getViewInstanceUpgradableMinorVersionsUri(version string, InstanceId string, Locale string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_RDS + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceId + bce.URI_PREFIX + CONSTANT_UPGRADE_MINOR_VERSION_LIST
}
