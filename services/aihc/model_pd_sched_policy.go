package aihc

type PdSchedPolicy struct {
	PrefillPolicy *string `json:"prefillPolicy,omitempty"`
	DecodePolicy  *string `json:"decodePolicy,omitempty"`
}
