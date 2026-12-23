package finance

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryMonthlyProductBillResponse struct {
	bce.BaseResponse
	BillBeginTime *string               `json:"billBeginTime,omitempty"`
	BillEndTime   *string               `json:"billEndTime,omitempty"`
	AccountId     *string               `json:"accountId,omitempty"`
	LoginName     *string               `json:"loginName,omitempty"`
	SubAccountId  *string               `json:"subAccountId,omitempty"`
	SubLoginName  *string               `json:"subLoginName,omitempty"`
	OuName        *string               `json:"ouName,omitempty"`
	Data          *ProductMonthBillItem `json:"data,omitempty"`
}
