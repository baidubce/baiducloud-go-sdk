package kms

type SecretBccModel struct {
	UserName    *string `json:"UserName,omitempty"`
	Password    *string `json:"Password,omitempty"`
	PrivateKey  *string `json:"PrivateKey,omitempty"`
	PublicKey   *string `json:"PublicKey,omitempty"`
	FingerPrint *string `json:"FingerPrint,omitempty"`
}
