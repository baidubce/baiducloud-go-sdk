package cprom

import "github.com/baidubce/baiducloud-go-sdk/bce"

type RemoteReadResponse struct {
	bce.BaseResponse
	Status           *string                 `json:"status,omitempty"`
	IsPartial        *bool                   `json:"isPartial,omitempty"`
	Data             *interface{}            `json:"data,omitempty"`
	DataResultType   *string                 `json:"data.resultType,omitempty"`
	DataResult       []*interface{}          `json:"data.result,omitempty"`
	DataResultMetric *map[string]interface{} `json:"data.result[].metric,omitempty"`
	DataResultValues []*interface{}          `json:"data.result[].values,omitempty"`
	DataResultValue  []*interface{}          `json:"data.result[].value,omitempty"`
}
