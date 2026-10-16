package cfc

type UpdateTriggerRequest struct {
	RelationId *string                `json:"RelationId,omitempty"`
	Sid        *string                `json:"Sid,omitempty"`
	Target     *string                `json:"Target,omitempty"`
	Source     *string                `json:"Source,omitempty"`
	Data       *RelationConfiguration `json:"Data,omitempty"`
}
