package cce

type InspectionConfig struct {
	IsInspectionEnabled *bool   `json:"isInspectionEnabled,omitempty"`
	InspectionFrequency *string `json:"inspectionFrequency,omitempty"`
}
