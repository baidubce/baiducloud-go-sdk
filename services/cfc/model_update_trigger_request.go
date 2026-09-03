package cfc

type UpdateTriggerRequest struct {
	RelationId *string            `json:"RelationId,omitempty"`
	Target     *string            `json:"Target,omitempty"`
	Source     *string            `json:"Source,omitempty"`
	Data       *map[string]string `json:"Data,omitempty"`
}
