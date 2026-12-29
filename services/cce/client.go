package cce

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "cce." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_V2 = "v2"

	CONSTANT_CLUSTER = "cluster"

	CONSTANT_INSTANCEGROUPS = "instancegroups"

	CONSTANT_INSPECTION_IS_RUNNING = "inspection_is_running"

	CONSTANT_CLUSTER_I_D = "[clusterID]"

	CONSTANT_INSTANCEGROUP = "instancegroup"

	CONSTANT_INSTANCE_GROUP_I_D = "[instanceGroupID]"

	CONSTANT_ATTACH_INSTANCES = "attachInstances"

	CONSTANT_DIAGNOSIS = "diagnosis"

	CONSTANT_REPORT = "report"

	CONSTANT_ADDON = "addon"

	CONSTANT_INSPECTION = "inspection"

	CONSTANT_AUTOSCALER = "autoscaler"

	CONSTANT_NET = "net"

	CONSTANT_RECOMMEND_CONTAINER_CIDR = "recommend_container_cidr"

	CONSTANT_KUBECONFIG = "kubeconfig"

	CONSTANT_ADMIN = "admin"

	CONSTANT_REPLICAS = "replicas"

	CONSTANT_TASKS = "tasks"

	CONSTANT_INSTANCES = "instances"

	CONSTANT_SYNC = "sync"

	CONSTANT_DIAGNOSES = "diagnoses"

	CONSTANT_KMSENCRYPTION = "kmsencryption"

	CONSTANT_INSTANCE = "instance"

	CONSTANT_CHECK_AUXILIARYIP_CIDR = "check_auxiliaryip_cidr"

	CONSTANT_UPGRADE = "upgrade"

	CONSTANT_FORBIDDELETE = "forbiddelete"

	CONSTANT_SCALEUP = "scaleup"

	CONSTANT_INSPECTIONS = "inspections"

	CONSTANT_INSTANCE_SCALE_DOWN = "instanceScaleDown"

	CONSTANT_RECOMMEND_CLUSTERIP_CIDR = "recommend_clusterip_cidr"

	CONSTANT_APISERVERCERTSAN = "apiservercertsan"

	CONSTANT_CHECK_CLUSTERIP_CIDR = "check_clusterip_cidr"

	CONSTANT_INSPECTION_PLAN = "inspection_plan"

	CONSTANT_API = "api"

	CONSTANT_CCE = "cce"

	CONSTANT_ARTIFACT_SERVICE = "artifact-service"

	CONSTANT_V1 = "v1"

	CONSTANT_MACHINE_SPECS = "machine-specs"

	CONSTANT_INSPECTION_REPORTER_TYPE = "inspection_reporter_type"

	CONSTANT_EVENT = "event"

	CONSTANT_INSPECTION_ITEMS = "inspection_items"

	CONSTANT_TASK = "task"

	CONSTANT_INSPECTION_LATEST_REPORT = "inspection_latest_report"

	CONSTANT_CHECK_CONTAINER_NETWORK_CIDR = "check_container_network_cidr"

	CONSTANT_CLUSTERS = "clusters"

	CONSTANT_SCALEDOWN = "scaledown"
)

// Client of cce service is a kind of BceClient, so derived from BceClient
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

func getBatchCreateDiagnosisTasksUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_DIAGNOSES
}
func getCheckAuxiliaryIPCIDRUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_NET + bce.URI_PREFIX + CONSTANT_CHECK_AUXILIARYIP_CIDR
}
func getCheckClusterIPCIDRUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_NET + bce.URI_PREFIX + CONSTANT_CHECK_CLUSTERIP_CIDR
}
func getCheckContainerNetworkCIDRUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_NET + bce.URI_PREFIX + CONSTANT_CHECK_CONTAINER_NETWORK_CIDR
}
func getCreateAClusterV2Uri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER
}
func getCreateAShrinkingNodeGroupTaskV2Uri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + InstanceGroupID + bce.URI_PREFIX + CONSTANT_SCALEDOWN
}
func getCreateAnAutoscalerV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_AUTOSCALER + bce.URI_PREFIX + ClusterID
}
func getCreateDiagnosisTaskUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_DIAGNOSIS
}
func getCreateExpansionNodeGroupTaskV2Uri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + InstanceGroupID + bce.URI_PREFIX + CONSTANT_SCALEUP
}
func getCreateInspectionUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION
}
func getCreateNodeGroupV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP
}
func getDeleteClusterUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID
}
func getDeleteNodeGroupV2Uri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + InstanceGroupID
}
func getDeleteNodesClusterScalingV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCES
}
func getGetAdminKubeconfigUri(ClusterID string, Type string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_KUBECONFIG + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_ADMIN + bce.URI_PREFIX + Type
}
func getGetClusterUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID
}
func getGetClusterEventStepsUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_EVENT + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID
}
func getGetComponentStatusV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_ADDON
}
func getGetDiagnosisReportDetailUri(ClusterID string, TaskID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_DIAGNOSIS + bce.URI_PREFIX + TaskID + bce.URI_PREFIX + CONSTANT_REPORT
}
func getGetInspectionItemsUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION_ITEMS
}
func getGetInspectionSubscriptionConfigUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION_PLAN
}
func getGetLatestReportUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION_LATEST_REPORT
}
func getGetNodeDetailsV2Uri(ClusterID string, InstanceID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceID
}
func getGetNodeGroupDetailsV2Uri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + InstanceGroupID
}
func getGetPackageListV2Uri() string {
	return bce.URI_PREFIX + CONSTANT_API + bce.URI_PREFIX + CONSTANT_CCE + bce.URI_PREFIX + CONSTANT_ARTIFACT_SERVICE + bce.URI_PREFIX + CONSTANT_V1 + bce.URI_PREFIX + CONSTANT_MACHINE_SPECS
}
func getGetReportByTaskIDUri(ClusterID string, TaskID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION + bce.URI_PREFIX + TaskID + bce.URI_PREFIX + CONSTANT_REPORT
}
func getGetReportConfigUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION_REPORTER_TYPE
}
func getGetReportListUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTIONS
}
func getGetTaskListV2Uri(TaskType string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_TASKS + bce.URI_PREFIX + TaskType
}
func getGetTheListOfClusterNodeGroupsV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUPS
}
func getGetTheListOfClusterNodesV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCES
}
func getHasInspectingTaskUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION_IS_RUNNING
}
func getInstallAddonUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_ADDON
}
func getListClustersUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTERS
}
func getListDiagnosisReportsUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_DIAGNOSES
}
func getModifyIGAutoScalerUri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + InstanceGroupID + bce.URI_PREFIX + CONSTANT_AUTOSCALER
}
func getModifyNodeGroupNodeShrinkProtectionStatusV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCE_SCALE_DOWN
}
func getModifyTheNumberOfNodeReplicasInANodeGroupV2Uri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + InstanceGroupID + bce.URI_PREFIX + CONSTANT_REPLICAS
}
func getMoveIntoAnExistingNodeV2Uri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + CONSTANT_CLUSTER_I_D + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + CONSTANT_INSTANCE_GROUP_I_D + bce.URI_PREFIX + CONSTANT_ATTACH_INSTANCES
}
func getQueryTheConfigurationOfAutoscalerV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_AUTOSCALER + bce.URI_PREFIX + ClusterID
}
func getRecommendClusterIPCIDRUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_NET + bce.URI_PREFIX + CONSTANT_RECOMMEND_CLUSTERIP_CIDR
}
func getRecommendContainerCIDRUri() string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_NET + bce.URI_PREFIX + CONSTANT_RECOMMEND_CONTAINER_CIDR
}
func getRetrieveTheNodeGroupNodeListV2Uri(ClusterID string, InstanceGroupID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCEGROUP + bce.URI_PREFIX + InstanceGroupID + bce.URI_PREFIX + CONSTANT_INSTANCES
}
func getStepsToObtainNodeEventsV2Uri(InstanceID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_EVENT + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceID
}
func getSynchronizeNodeMetadataV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_SYNC + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCES
}
func getUnInstallAddonUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_ADDON
}
func getUpdateAddonUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_ADDON
}
func getUpdateAutoscalerConfigurationV2Uri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_AUTOSCALER + bce.URI_PREFIX + ClusterID
}
func getUpdateClusterCertUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_APISERVERCERTSAN
}
func getUpdateClusterDeleteProtecUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_FORBIDDELETE
}
func getUpdateClusterDiskEncrypUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_KMSENCRYPTION
}
func getUpdateInspectionItemsUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION_ITEMS
}
func getUpdateInspectionSubscriptionConfigUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSPECTION_PLAN
}
func getUpdateNodeAttributesV2Uri(ClusterID string, InstanceID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_INSTANCE + bce.URI_PREFIX + InstanceID
}
func getUpgradeAddonUri(ClusterID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_CLUSTER + bce.URI_PREFIX + ClusterID + bce.URI_PREFIX + CONSTANT_ADDON + bce.URI_PREFIX + CONSTANT_UPGRADE
}
func getViewTaskDetailsV2Uri(TaskType string, TaskID string) string {
	return bce.URI_PREFIX + CONSTANT_V2 + bce.URI_PREFIX + CONSTANT_TASK + bce.URI_PREFIX + TaskType + bce.URI_PREFIX + TaskID
}
