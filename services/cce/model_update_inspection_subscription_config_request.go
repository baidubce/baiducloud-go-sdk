package cce

type UpdateInspectionSubscriptionConfigRequest struct {
	ClusterID          *string             `json:"-"`
	InspectionConfig   *InspectionConfig   `json:"inspectionConfig,omitempty"`
	SubscriptionConfig *SubscriptionConfig `json:"subscriptionConfig,omitempty"`
}
