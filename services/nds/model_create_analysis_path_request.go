package nds

type CreateAnalysisPathRequest struct {
	ClientToken  *string `json:"-"`
	Name         *string `json:"name,omitempty"`
	Description  *string `json:"description,omitempty"`
	SourceType   *string `json:"sourceType,omitempty"`
	SourceRegion *string `json:"sourceRegion,omitempty"`
	SourceVpcId  *string `json:"sourceVpcId,omitempty"`
	SourceIp     *string `json:"sourceIp,omitempty"`
	SourcePort   *int32  `json:"sourcePort,omitempty"`
	SourceId     *string `json:"sourceId,omitempty"`
	DestType     *string `json:"destType,omitempty"`
	DestRegion   *string `json:"destRegion,omitempty"`
	DestVpcId    *string `json:"destVpcId,omitempty"`
	DestIp       *string `json:"destIp,omitempty"`
	DestPort     *int32  `json:"destPort,omitempty"`
	DestId       *string `json:"destId,omitempty"`
	Protocol     *string `json:"protocol,omitempty"`
}
