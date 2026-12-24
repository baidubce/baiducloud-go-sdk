package cloudflow

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "cloudflow." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_V1 = "v1"
)

// Client of cloudflow service is a kind of BceClient, so derived from BceClient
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

func getCreateMigrationFromListUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getCreateMigrationTaskUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getDeleteMigrationTaskUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getGetMigrationResultUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getGetMigrationTaskUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getListAgentsUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getListMigrationTasksSimpleUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getPauseMigrationTaskUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getResumeMigrationTaskUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
func getRetryMigrationTaskUri() string {
	return bce.URI_PREFIX + CONSTANT_V1
}
