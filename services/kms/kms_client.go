package kms

import (
	"github.com/baidubce/baiducloud-go-sdk/bce"
	"github.com/baidubce/baiducloud-go-sdk/core/http"
	"github.com/baidubce/baiducloud-go-sdk/core/util"
)

const ()

// CalculateDigest
//
// PARAMS:
//   - request: the arguments to CalculateDigest
//
// RETURNS:
//   - CalculateDigestResponse: The return type of the CalculateDigest interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CalculateDigest(request *CalculateDigestRequest) (*CalculateDigestResponse, error) {
	result := &CalculateDigestResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCalculateDigestUri()).
		WithQueryParamFilter("action", "CalculateDigest").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CancelKeyDeletion
//
// PARAMS:
//   - request: the arguments to CancelKeyDeletion
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) CancelKeyDeletion(request *CancelKeyDeletionRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCancelKeyDeletionUri()).
		WithQueryParamFilter("action", "CancelKeyDeletion").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// CreateKey
//
// PARAMS:
//   - request: the arguments to CreateKey
//
// RETURNS:
//   - CreateKeyResponse: The return type of the CreateKey interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateKey(request *CreateKeyRequest) (*CreateKeyResponse, error) {
	result := &CreateKeyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateKeyUri()).
		WithQueryParamFilter("action", "CreateKey").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CreateSecret
//
// PARAMS:
//   - request: the arguments to CreateSecret
//
// RETURNS:
//   - CreateSecretResponse: The return type of the CreateSecret interface.
//   - error: nil if success otherwise the specific error
func (c *Client) CreateSecret(request *CreateSecretRequest) (*CreateSecretResponse, error) {
	result := &CreateSecretResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getCreateSecretUri()).
		WithQueryParamFilter("action", "CreateSecret").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Decrypt
//
// PARAMS:
//   - request: the arguments to Decrypt
//
// RETURNS:
//   - DecryptResponse: The return type of the Decrypt interface.
//   - error: nil if success otherwise the specific error
func (c *Client) Decrypt(request *DecryptRequest) (*DecryptResponse, error) {
	result := &DecryptResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDecryptUri()).
		WithQueryParamFilter("action", "Decrypt").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DescribeKey
//
// PARAMS:
//   - request: the arguments to DescribeKey
//
// RETURNS:
//   - DescribeKeyResponse: The return type of the DescribeKey interface.
//   - error: nil if success otherwise the specific error
func (c *Client) DescribeKey(request *DescribeKeyRequest) (*DescribeKeyResponse, error) {
	result := &DescribeKeyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDescribeKeyUri()).
		WithQueryParamFilter("action", "DescribeKey").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// DisableKey
//
// PARAMS:
//   - request: the arguments to DisableKey
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) DisableKey(request *DisableKeyRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getDisableKeyUri()).
		WithQueryParamFilter("action", "DisableKey").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// EnableKey
//
// PARAMS:
//   - request: the arguments to EnableKey
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) EnableKey(request *EnableKeyRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getEnableKeyUri()).
		WithQueryParamFilter("action", "EnableKey").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// EnableRotation
//
// PARAMS:
//   - request: the arguments to EnableRotation
//
// RETURNS:
//   - EnableRotationResponse: The return type of the EnableRotation interface.
//   - error: nil if success otherwise the specific error
func (c *Client) EnableRotation(request *EnableRotationRequest) (*EnableRotationResponse, error) {
	result := &EnableRotationResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getEnableRotationUri()).
		WithQueryParamFilter("action", "EnableRotation").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Encrypt
//
// PARAMS:
//   - request: the arguments to Encrypt
//
// RETURNS:
//   - EncryptResponse: The return type of the Encrypt interface.
//   - error: nil if success otherwise the specific error
func (c *Client) Encrypt(request *EncryptRequest) (*EncryptResponse, error) {
	result := &EncryptResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getEncryptUri()).
		WithQueryParamFilter("action", "Encrypt").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GenerateDataKey
//
// PARAMS:
//   - request: the arguments to GenerateDataKey
//
// RETURNS:
//   - GenerateDataKeyResponse: The return type of the GenerateDataKey interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GenerateDataKey(request *GenerateDataKeyRequest) (*GenerateDataKeyResponse, error) {
	result := &GenerateDataKeyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getGenerateDataKeyUri()).
		WithQueryParamFilter("action", "GenerateDataKey").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetParametersForImport
//
// PARAMS:
//   - request: the arguments to GetParametersForImport
//
// RETURNS:
//   - GetParametersForImportResponse: The return type of the GetParametersForImport interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetParametersForImport(request *GetParametersForImportRequest) (*GetParametersForImportResponse, error) {
	result := &GetParametersForImportResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getGetParametersForImportUri()).
		WithQueryParamFilter("action", "GetParametersForImport").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetSecretInfo
//
// PARAMS:
//   - request: the arguments to GetSecretInfo
//
// RETURNS:
//   - GetSecretInfoResponse: The return type of the GetSecretInfo interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetSecretInfo(request *GetSecretInfoRequest) (*GetSecretInfoResponse, error) {
	result := &GetSecretInfoResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getGetSecretInfoUri()).
		WithQueryParamFilter("action", "GetSecretInfo").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// GetSecretValue
//
// PARAMS:
//   - request: the arguments to GetSecretValue
//
// RETURNS:
//   - GetSecretValueResponse: The return type of the GetSecretValue interface.
//   - error: nil if success otherwise the specific error
func (c *Client) GetSecretValue(request *GetSecretValueRequest) (*GetSecretValueResponse, error) {
	result := &GetSecretValueResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getGetSecretValueUri()).
		WithQueryParamFilter("action", "GetSecretValue").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ImportAsymmetricKey
//
// PARAMS:
//   - request: the arguments to ImportAsymmetricKey
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ImportAsymmetricKey(request *ImportAsymmetricKeyRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getImportAsymmetricKeyUri()).
		WithQueryParamFilter("action", "ImportAsymmetricKey").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// ImportKey
//
// PARAMS:
//   - request: the arguments to ImportKey
//
// RETURNS:

// - error: nil if success otherwise the specific error
func (c *Client) ImportKey(request *ImportKeyRequest) error {
	return bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getImportKeyUri()).
		WithQueryParamFilter("action", "ImportKey").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		Do()
}

// ListSecrets
//
// PARAMS:
//   - request: the arguments to ListSecrets
//
// RETURNS:
//   - ListSecretsResponse: The return type of the ListSecrets interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ListSecrets(request *ListSecretsRequest) (*ListSecretsResponse, error) {
	result := &ListSecretsResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getListSecretsUri()).
		WithQueryParamFilter("action", "ListSecrets").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// PutSecretValue
//
// PARAMS:
//   - request: the arguments to PutSecretValue
//
// RETURNS:
//   - PutSecretValueResponse: The return type of the PutSecretValue interface.
//   - error: nil if success otherwise the specific error
func (c *Client) PutSecretValue(request *PutSecretValueRequest) (*PutSecretValueResponse, error) {
	result := &PutSecretValueResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getPutSecretValueUri()).
		WithQueryParamFilter("action", "PutSecretValue").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ScheduleKeyDeletion
//
// PARAMS:
//   - request: the arguments to ScheduleKeyDeletion
//
// RETURNS:
//   - ScheduleKeyDeletionResponse: The return type of the ScheduleKeyDeletion interface.
//   - error: nil if success otherwise the specific error
func (c *Client) ScheduleKeyDeletion(request *ScheduleKeyDeletionRequest) (*ScheduleKeyDeletionResponse, error) {
	result := &ScheduleKeyDeletionResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getScheduleKeyDeletionUri()).
		WithQueryParamFilter("action", "ScheduleKeyDeletion").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Sign
//
// PARAMS:
//   - request: the arguments to Sign
//
// RETURNS:
//   - SignResponse: The return type of the Sign interface.
//   - error: nil if success otherwise the specific error
func (c *Client) Sign(request *SignRequest) (*SignResponse, error) {
	result := &SignResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getSignUri()).
		WithQueryParamFilter("action", "Sign").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Verify
//
// PARAMS:
//   - request: the arguments to Verify
//
// RETURNS:
//   - VerifyResponse: The return type of the Verify interface.
//   - error: nil if success otherwise the specific error
func (c *Client) Verify(request *VerifyRequest) (*VerifyResponse, error) {
	result := &VerifyResponse{}
	err := bce.NewRequestBuilder(c).
		WithMethod(http.POST).
		WithURL(getVerifyUri()).
		WithQueryParamFilter("action", "Verify").
		WithQueryParamFilter("action", util.StringValue(request.Action)).
		WithBody(request).
		WithResult(result).
		Do()
	if err != nil {
		return nil, err
	}
	return result, nil
}
