package apm

type CreateSkillRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	File        *string `json:"file,omitempty"`
}
