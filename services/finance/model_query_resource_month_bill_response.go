package finance

import "github.com/baidubce/baiducloud-go-sdk/bce"

type QueryResourceMonthBillResponse struct {
	bce.BaseResponse
	BillMonth    *string                      `json:"billMonth,omitempty"`
	BeginTime    *string                      `json:"beginTime,omitempty"`
	EndTime      *string                      `json:"endTime,omitempty"`
	AccountId    *string                      `json:"accountId,omitempty"`
	LoginName    *string                      `json:"loginName,omitempty"`
	SubAccountId *string                      `json:"subAccountId,omitempty"`
	SubLoginName *string                      `json:"subLoginName,omitempty"`
	OuName       *string                      `json:"ouName,omitempty"`
	PageNo       *int32                       `json:"pageNo,omitempty"`
	PageSize     *int32                       `json:"pageSize,omitempty"`
	TotalCount   *int32                       `json:"totalCount,omitempty"`
	Bills        []*ResourceMonthInstanceBill `json:"bills,omitempty"`
}
