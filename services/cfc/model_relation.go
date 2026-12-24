package cfc

type Relation struct {
	RelationId *string                        `json:"RelationId,omitempty"`
	Sid        *string                        `json:"Sid,omitempty"`
	Source     *string                        `json:"Source,omitempty"`
	Target     *string                        `json:"Target,omitempty"`
	Data       *RelationResponseConfiguration `json:"Data,omitempty"`
}
