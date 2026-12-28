package apm

type EvalParameterDef struct {
	Name          *string   `json:"name,omitempty"`
	Label         *string   `json:"label,omitempty"`
	ApmType       *string   `json:"type,omitempty"`
	Required      *bool     `json:"required,omitempty"`
	Options       []*string `json:"options,omitempty"`
	DefaultValues []*string `json:"defaultValues,omitempty"`
}
