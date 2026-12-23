package finance

type QueryResourceMonthBillRequest struct {
	Month             *string `json:"-"`
	BeginTime         *string `json:"-"`
	EndTime           *string `json:"-"`
	Granularity       *string `json:"-"`
	ProductType       *string `json:"-"`
	ServiceType       *string `json:"-"`
	InstanceId        *string `json:"-"`
	QueryAccountId    *string `json:"-"`
	ShowControversial *bool   `json:"-"`
	DisplaySystemUnit *string `json:"-"`
	PageNo            *int32  `json:"-"`
	PageSize          *int32  `json:"-"`
}
