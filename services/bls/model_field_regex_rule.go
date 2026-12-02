package bls

type FieldRegexRule struct {
	Field *string `json:"field,omitempty"`
	Regex *string `json:"regex,omitempty"`
}
