package cfc

type CreateTriggerRequest struct {
	Target *string            `json:"Target,omitempty"`
	Source *string            `json:"Source,omitempty"`
	Data   *map[string]string `json:"Data,omitempty"`
}
