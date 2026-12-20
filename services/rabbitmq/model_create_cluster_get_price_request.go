package rabbitmq

type CreateClusterGetPriceRequest struct {
	Payment             *string `json:"payment,omitempty"`
	TimeLength          *int32  `json:"timeLength,omitempty"`
	TimeUnit            *string `json:"timeUnit,omitempty"`
	NodeType            *string `json:"nodeType,omitempty"`
	NumberOfBrokerNodes *int32  `json:"numberOfBrokerNodes,omitempty"`
	StorageType         *string `json:"storageType,omitempty"`
	StorageSize         *int32  `json:"storageSize,omitempty"`
}
