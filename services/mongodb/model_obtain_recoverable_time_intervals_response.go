package mongodb

import "github.com/baidubce/baiducloud-go-sdk/bce"

type ObtainRecoverableTimeIntervalsResponse struct {
	bce.BaseResponse
	RecovableTimeRange []*interface{} `json:"recovableTimeRange,omitempty"`
}
