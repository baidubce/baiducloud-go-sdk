package cfc

// EventSourceMapping describes a mapping from a message source to a CFC function.
type EventSourceMapping struct {
	UUID                      *string `json:"UUID,omitempty"`
	BatchSize                 *int    `json:"BatchSize,omitempty"`
	Enabled                   *bool   `json:"Enabled,omitempty"`
	FunctionBrn               *string `json:"FunctionBrn,omitempty"`
	FunctionArn               *string `json:"FunctionArn,omitempty"`
	EventSourceBrn            *string `json:"EventSourceBrn,omitempty"`
	EventSourceArn            *string `json:"EventSourceArn,omitempty"`
	Type                      *string `json:"Type,omitempty"`
	FunctionName              *string `json:"FunctionName,omitempty"`
	StartingPosition          *string `json:"StartingPosition,omitempty"`
	StartingPositionTimestamp *string `json:"StartingPositionTimestamp,omitempty"`
	State                     *string `json:"State,omitempty"`
	StateTransitionReason     *string `json:"StateTransitionReason,omitempty"`
	LastProcessingResult      *string `json:"LastProcessingResult,omitempty"`
	LastModified              *string `json:"LastModified,omitempty"`
	WorkspaceID               *string `json:"WorkspaceID,omitempty"`
	ClusterID                 *string `json:"clusterID,omitempty"`
	ConsumerGroupID           *string `json:"ConsumerGroupId,omitempty"`
	AuthMode                  *string `json:"AuthMode,omitempty"`
}

// CreateEventSourceMappingRequest is the request for creating an event source mapping.
type CreateEventSourceMappingRequest struct {
	BatchSize                 *int    `json:"BatchSize,omitempty"`
	Enabled                   *bool   `json:"Enabled,omitempty"`
	EventSourceBrn            *string `json:"EventSourceBrn,omitempty"`
	Type                      *string `json:"Type,omitempty"`
	FunctionName              *string `json:"FunctionName,omitempty"`
	StartingPosition          *string `json:"StartingPosition,omitempty"`
	StartingPositionTimestamp *int64  `json:"StartingPositionTimestamp,omitempty"`
	WorkspaceID               *string `json:"WorkspaceID,omitempty"`
	ClusterID                 *string `json:"ClusterID,omitempty"`
	ConsumerGroupID           *string `json:"ConsumerGroupId,omitempty"`
	UserName                  *string `json:"UserName,omitempty"`
	Password                  *string `json:"Password,omitempty"`
}

// GetEventSourceMappingRequest is the request for retrieving one event source mapping.
type GetEventSourceMappingRequest struct {
	UUID *string `json:"-"`
}

// ListEventSourceMappingsRequest is the request for listing event source mappings.
type ListEventSourceMappingsRequest struct {
	FunctionName *string `json:"-"`
	Marker       *string `json:"-"`
	MaxItems     *int    `json:"-"`
}

// ListEventSourceMappingsResponse is the response for listing event source mappings.
type ListEventSourceMappingsResponse struct {
	EventSourceMappings []*EventSourceMapping `json:"EventSourceMappings,omitempty"`
	NextMarker          *string               `json:"NextMarker,omitempty"`
}

// UpdateEventSourceMappingRequest is the request for updating an event source mapping.
type UpdateEventSourceMappingRequest struct {
	UUID                      *string `json:"-"`
	BatchSize                 *int    `json:"BatchSize,omitempty"`
	Enabled                   *bool   `json:"Enabled,omitempty"`
	EventSourceBrn            *string `json:"EventSourceBrn,omitempty"`
	Type                      *string `json:"Type,omitempty"`
	FunctionName              *string `json:"FunctionName,omitempty"`
	StartingPosition          *string `json:"StartingPosition,omitempty"`
	StartingPositionTimestamp *int64  `json:"StartingPositionTimestamp,omitempty"`
	WorkspaceID               *string `json:"WorkspaceID,omitempty"`
	ClusterID                 *string `json:"ClusterID,omitempty"`
	ConsumerGroupID           *string `json:"ConsumerGroupId,omitempty"`
	UserName                  *string `json:"UserName,omitempty"`
	Password                  *string `json:"Password,omitempty"`
}

// DeleteEventSourceMappingRequest is the request for deleting an event source mapping.
type DeleteEventSourceMappingRequest struct {
	UUID *string `json:"-"`
}
