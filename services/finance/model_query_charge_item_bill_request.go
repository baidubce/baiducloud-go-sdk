package finance

type QueryChargeItemBillRequest struct {
	BillMonth      *string `json:"billMonth,omitempty"`
	BeginTime      *string `json:"beginTime,omitempty"`
	EndTime        *string `json:"endTime,omitempty"`
	ServiceType    *string `json:"serviceType,omitempty"`
	QueryAccountId *string `json:"queryAccountId,omitempty"`
	PageNo         *int32  `json:"pageNo,omitempty"`
	PageSize       *int32  `json:"pageSize,omitempty"`
}
