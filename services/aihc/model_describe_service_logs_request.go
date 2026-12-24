package aihc

type DescribeServiceLogsRequest struct {
	ServiceId  *string `json:"serviceId,omitempty"`
	InstanceId *string `json:"instanceId,omitempty"`
	StartTime  *string `json:"startTime,omitempty"`
	EndTime    *string `json:"endTime,omitempty"`
	Keywords   *string `json:"keywords,omitempty"`
	Sort       *string `json:"sort,omitempty"`
	MaxLines   *int32  `json:"maxLines,omitempty"`
	Marker     *string `json:"marker,omitempty"`
}
