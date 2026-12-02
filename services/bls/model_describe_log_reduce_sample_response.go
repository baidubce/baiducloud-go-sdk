package bls

import "github.com/baidubce/baiducloud-go-sdk/bce"

type DescribeLogReduceSampleResponse struct {
	bce.BaseResponse
	Success         *bool            `json:"success,omitempty"`
	Code            *string          `json:"code,omitempty"`
	Message         *string          `json:"message,omitempty"`
	IsPhraseQuery   *bool            `json:"isPhraseQuery,omitempty"`
	ResultSet       *ResultSet       `json:"resultSet,omitempty"`
	DatasetScanInfo *DatasetScanInfo `json:"datasetScanInfo,omitempty"`
	NextMarker      *string          `json:"nextMarker,omitempty"`
}
