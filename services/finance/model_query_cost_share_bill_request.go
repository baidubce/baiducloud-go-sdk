package finance

type QueryCostShareBillRequest struct {
	Month             *string `json:"-"`
	StartDay          *string `json:"-"`
	EndDay            *string `json:"-"`
	QueryAccountId    *string `json:"-"`
	ProductType       *string `json:"-"`
	ServiceType       *string `json:"-"`
	ShowDeductPrice   *bool   `json:"-"`
	ShowControversial *bool   `json:"-"`
	DisplaySystemUnit *string `json:"-"`
	PageNo            *int32  `json:"-"`
	PageSize          *int32  `json:"-"`
}
