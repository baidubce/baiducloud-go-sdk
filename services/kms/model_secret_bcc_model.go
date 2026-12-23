package kms

import "encoding/json"

type SecretBccModel struct {
	UserName    *string `json:"UserName,omitempty"`
	Password    *string `json:"Password,omitempty"`
	PrivateKey  *string `json:"PrivateKey,omitempty"`
	PublicKey   *string `json:"PublicKey,omitempty"`
	FingerPrint *string `json:"FingerPrint,omitempty"`
}

// SecretBccList accepts both the documented array and the single object
// returned by KMS for a BCC secret.
type SecretBccList []*SecretBccModel

func (list *SecretBccList) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '{' {
		var item SecretBccModel
		if err := json.Unmarshal(data, &item); err != nil {
			return err
		}
		*list = SecretBccList{&item}
		return nil
	}
	return json.Unmarshal(data, (*[]*SecretBccModel)(list))
}
