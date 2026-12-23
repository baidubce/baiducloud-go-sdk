package kms

type AccountModel struct {
	Account  *string `json:"Account,omitempty"`
	Password *string `json:"Password,omitempty"`
}
