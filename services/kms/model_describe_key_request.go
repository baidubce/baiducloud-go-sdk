package kms

type DescribeKeyRequest struct {
	Action *string `json:"-"`
	KeyId  *string `json:"keyId,omitempty"`
}
