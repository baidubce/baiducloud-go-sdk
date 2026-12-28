package apm

type UpdateSkillRequest struct {
	Id          *string `json:"id,omitempty"`
	Description *string `json:"description,omitempty"`
	File        *string `json:"file,omitempty"`
}
