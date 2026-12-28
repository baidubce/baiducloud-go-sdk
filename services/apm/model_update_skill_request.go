package apm

import "io"

type UpdateSkillRequest struct {
	Id          *string       `json:"id,omitempty"`
	Description *string       `json:"description,omitempty"`
	File        io.ReadCloser `json:"-"`
}
