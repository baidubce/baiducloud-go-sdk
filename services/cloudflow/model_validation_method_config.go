package cloudflow

type ValidationMethodConfig struct {
	EnableCRC64ECMAValidation *bool `json:"enableCRC64ECMAValidation,omitempty"`
	EnableMD5Validation       *bool `json:"enableMD5Validation,omitempty"`
}
