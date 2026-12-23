package rabbitmq

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "rabbitmq." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_CLUSTERS = "clusters"

	CONSTANT_ACTIONS = "actions"

	CONSTANT_SECURITY_GROUPS = "security-groups"

	CONSTANT_EXPAND_BROKER_DISK_CAPACITY = "expand-broker-disk-capacity"

	CONSTANT_INCREASE_BROKER_COUNT = "increase-broker-count"

	CONSTANT_START = "start"

	CONSTANT_ACCESS_ENDPOINTS = "access-endpoints"

	CONSTANT_NODES = "nodes"

	CONSTANT_UPDATE_BROKER_NODE_TYPE = "update-broker-node-type"

	CONSTANT_PUBLIC_ACCESS = "public-access"

	CONSTANT_SWITCH = "switch"

	CONSTANT_OPERATIONS = "operations"

	CONSTANT_STOP = "stop"
)

// Client of rabbitmq service is a kind of BceClient, so derived from BceClient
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

func NewClientWithApiKey(apiKey, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithApiKey(apiKey, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{client}, nil
}

func NewClientWithAccessToken(apiKey, secretKey, endPoint string) (*Client, error) {
	if len(endPoint) == 0 {
		endPoint = DEFAULT_ENDPOINT
	}
	client, err := bce.NewBceClientWithAccessToken(apiKey, secretKey, endPoint)
	if err != nil {
		return nil, err
	}
	return &Client{client}, nil
}

func getCreateClusterUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS
}
func getDeleteClusterUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId
}
func getExpandBrokerDiskCapacityUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_EXPAND_BROKER_DISK_CAPACITY
}
func getGetActionUri(version string, ClusterId string, ActionId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_ACTIONS + bce.URI_PREFIX + ActionId
}
func getGetClusterAccessEndpointsUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_ACCESS_ENDPOINTS
}
func getGetClusterDetailUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId
}
func getGetClusterNodesUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_NODES
}
func getGetOperationUri(version string, ClusterId string, ActionId string, OperationId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_ACTIONS + bce.URI_PREFIX + ActionId + bce.URI_PREFIX + CONSTANT_OPERATIONS + bce.URI_PREFIX + OperationId
}
func getIncreaseBrokerCountUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_INCREASE_BROKER_COUNT
}
func getListActionsUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_ACTIONS
}
func getListClustersUri(version string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS
}
func getStartClusterUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_START
}
func getStopClusterUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_STOP
}
func getSwitchClusterPublicAccessUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_PUBLIC_ACCESS + bce.URI_PREFIX + CONSTANT_SWITCH
}
func getUpdateBrokerNodeTypeUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_UPDATE_BROKER_NODE_TYPE
}
func getUpdateSecurityGroupsUri(version string, ClusterId string) string {
	return bce.URI_PREFIX + version + bce.URI_PREFIX + CONSTANT_CLUSTERS + bce.URI_PREFIX + ClusterId + bce.URI_PREFIX + CONSTANT_SECURITY_GROUPS
}
