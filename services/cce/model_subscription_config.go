package cce

type SubscriptionConfig struct {
	IsSubscriptionEnabled *bool      `json:"isSubscriptionEnabled,omitempty"`
	SubscriptionFrequency *string    `json:"subscriptionFrequency,omitempty"`
	ReceiveMethod         [][]string `json:"receiveMethod,omitempty"`
}
