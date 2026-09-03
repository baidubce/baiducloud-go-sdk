package cfc

type RelationConfiguration struct {
	Resource           *string   `json:"Resource,omitempty"`
	Status             *string   `json:"Status,omitempty"`
	EventType          []*string `json:"EventType,omitempty"`
	Name               *string   `json:"Name,omitempty"`
	ResourcePath       *string   `json:"ResourcePath,omitempty"`
	Method             *string   `json:"Method,omitempty"`
	AuthType           *string   `json:"AuthType,omitempty"`
	Domains            []*string `json:"Domains,omitempty"`
	Remark             *string   `json:"Remark,omitempty"`
	Brn                *string   `json:"Brn,omitempty"`
	Enabled            *string   `json:"Enabled,omitempty"`
	Input              *string   `json:"Input,omitempty"`
	ScheduleExpression *string   `json:"ScheduleExpression,omitempty"`
}
