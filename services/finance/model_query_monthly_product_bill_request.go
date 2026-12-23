package finance

type QueryMonthlyProductBillRequest struct {
	BillMonth      *string `json:"-"`
	StartDay       *string `json:"-"`
	EndDay         *string `json:"-"`
	ServiceType    *string `json:"-"`
	ProductType    *string `json:"-"`
	QueryAccountId *string `json:"-"`
}
