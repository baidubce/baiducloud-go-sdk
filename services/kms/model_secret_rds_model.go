package kms

type SecretRdsModel struct {
	Account  *string `json:"Account,omitempty"`
	Password *string `json:"Password,omitempty"`
}
