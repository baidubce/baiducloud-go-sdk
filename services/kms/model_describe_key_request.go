package kms

type DescribeKeyRequest struct {
	KeyId *string `json:"keyId,omitempty"`
}
