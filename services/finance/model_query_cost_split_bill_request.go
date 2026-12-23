package finance

type QueryCostSplitBillRequest struct {
	Month          *string `json:"-"`
	StartDay       *string `json:"-"`
	EndDay         *string `json:"-"`
	QueryAccountId *string `json:"-"`
	ProductType    *string `json:"-"`
	ServiceType    *string `json:"-"`
	InstanceId     *string `json:"-"`
	PageNo         *int32  `json:"-"`
	PageSize       *int32  `json:"-"`
}
