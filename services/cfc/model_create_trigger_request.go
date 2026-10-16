package cfc

type CreateTriggerRequest struct {
	Target *string                `json:"Target,omitempty"`
	Source *string                `json:"Source,omitempty"`
	Data   *RelationConfiguration `json:"Data,omitempty"`
}
