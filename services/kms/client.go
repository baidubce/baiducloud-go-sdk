package kms

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
)

const (
	DEFAULT_ENDPOINT = "https://bkm." + bce.DEFAULT_REGION + ".baidubce.com"

	CONSTANT_SSM = "ssm"
)

// Client of kms service is a kind of BceClient, so derived from BceClient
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

func getCalculateDigestUri() string {
	return bce.URI_PREFIX
}
func getCancelKeyDeletionUri() string {
	return bce.URI_PREFIX
}
func getCreateKeyUri() string {
	return bce.URI_PREFIX
}
func getCreateSecretUri() string {
	return bce.URI_PREFIX + CONSTANT_SSM
}
func getDecryptUri() string {
	return bce.URI_PREFIX
}
func getDescribeKeyUri() string {
	return bce.URI_PREFIX
}
func getDisableKeyUri() string {
	return bce.URI_PREFIX
}
func getEnableKeyUri() string {
	return bce.URI_PREFIX
}
func getEnableRotationUri() string {
	return bce.URI_PREFIX
}
func getEncryptUri() string {
	return bce.URI_PREFIX
}
func getGenerateDataKeyUri() string {
	return bce.URI_PREFIX
}
func getGetParametersForImportUri() string {
	return bce.URI_PREFIX
}
func getGetSecretInfoUri() string {
	return bce.URI_PREFIX + CONSTANT_SSM
}
func getGetSecretValueUri() string {
	return bce.URI_PREFIX + CONSTANT_SSM
}
func getImportAsymmetricKeyUri() string {
	return bce.URI_PREFIX
}
func getImportKeyUri() string {
	return bce.URI_PREFIX
}
func getListSecretsUri() string {
	return bce.URI_PREFIX + CONSTANT_SSM
}
func getPutSecretValueUri() string {
	return bce.URI_PREFIX + CONSTANT_SSM
}
func getScheduleKeyDeletionUri() string {
	return bce.URI_PREFIX
}
func getSignUri() string {
	return bce.URI_PREFIX
}
func getVerifyUri() string {
	return bce.URI_PREFIX
}
