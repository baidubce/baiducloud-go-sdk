package apm

import "io"

type CreateSkillRequest struct {
	Name        *string       `json:"name,omitempty"`
	Description *string       `json:"description,omitempty"`
	File        io.ReadCloser `json:"-"`
}
