package finance

import "encoding/json"

type ShareBill struct {
	BillMonth                            *string      `json:"billMonth,omitempty"`
	BillDay                              *string      `json:"billDay,omitempty"`
	ProductType                          *string      `json:"productType,omitempty"`
	ProductTypeName                      *string      `json:"productTypeName,omitempty"`
	ServiceType                          *string      `json:"serviceType,omitempty"`
	ServiceTypeName                      *string      `json:"serviceTypeName,omitempty"`
	InstanceId                           *string      `json:"instanceId,omitempty"`
	ShortId                              *string      `json:"shortId,omitempty"`
	InstanceName                         *string      `json:"instanceName,omitempty"`
	ConfigurationCH                      *string      `json:"configurationCH,omitempty"`
	ChargeItem                           *string      `json:"chargeItem,omitempty"`
	ChargeItemDesc                       *string      `json:"chargeItemDesc,omitempty"`
	Tag                                  *string      `json:"tag,omitempty"`
	Region                               *string      `json:"region,omitempty"`
	RegionName                           *string      `json:"regionName,omitempty"`
	OrderId                              *string      `json:"orderId,omitempty"`
	OrderType                            *string      `json:"orderType,omitempty"`
	OrderTypeDesc                        *string      `json:"orderTypeDesc,omitempty"`
	CreateTime                           *string      `json:"createTime,omitempty"`
	ServiceStartTime                     *string      `json:"serviceStartTime,omitempty"`
	ServiceEndTime                       *string      `json:"serviceEndTime,omitempty"`
	ServiceTimeSpan                      *string      `json:"serviceTimeSpan,omitempty"`
	Capacity                             *string      `json:"capacity,omitempty"`
	Price                                *json.Number `json:"price,omitempty"`
	FinancePrice                         *json.Number `json:"financePrice,omitempty"`
	CatalogPrice                         *json.Number `json:"catalogPrice,omitempty"`
	CouponPrice                          *json.Number `json:"couponPrice,omitempty"`
	DiscountCouponPrice                  *json.Number `json:"discountCouponPrice,omitempty"`
	CashEquivalentCouponPrice            *json.Number `json:"cashEquivalentCouponPrice,omitempty"`
	DiscountPrice                        *json.Number `json:"discountPrice,omitempty"`
	SysGoldPrice                         *json.Number `json:"sysGoldPrice,omitempty"`
	SharePrice                           *json.Number `json:"sharePrice,omitempty"`
	ShareFinancePrice                    *json.Number `json:"shareFinancePrice,omitempty"`
	ShareCatalogPrice                    *json.Number `json:"shareCatalogPrice,omitempty"`
	SharePromotionPrice                  *json.Number `json:"sharePromotionPrice,omitempty"`
	ShareCouponPrice                     *json.Number `json:"shareCouponPrice,omitempty"`
	ShareDiscountCouponPrice             *json.Number `json:"shareDiscountCouponPrice,omitempty"`
	ShareCashEquivalentCouponPrice       *json.Number `json:"shareCashEquivalentCouponPrice,omitempty"`
	ShareDiscountPrice                   *json.Number `json:"shareDiscountPrice,omitempty"`
	ShareSysGoldPrice                    *json.Number `json:"shareSysGoldPrice,omitempty"`
	ShareAmount                          *json.Number `json:"shareAmount,omitempty"`
	DeductPackageFinancePrice            *json.Number `json:"deductPackageFinancePrice,omitempty"`
	AmountUnit                           *string      `json:"amountUnit,omitempty"`
	ShareDays                            *int32       `json:"shareDays,omitempty"`
	DeductShareFinancePrice              *json.Number `json:"deductShareFinancePrice,omitempty"`
	DeductShareCouponPrice               *json.Number `json:"deductShareCouponPrice,omitempty"`
	DeductShareDiscountCouponPrice       *json.Number `json:"deductShareDiscountCouponPrice,omitempty"`
	DeductShareCashEquivalentCouponPrice *json.Number `json:"deductShareCashEquivalentCouponPrice,omitempty"`
	DeductShareDiscountPrice             *json.Number `json:"deductShareDiscountPrice,omitempty"`
	ControversialItem                    *int32       `json:"controversialItem,omitempty"`
	OpTime                               *string      `json:"opTime,omitempty"`
	ConfirmTime                          *string      `json:"confirmTime,omitempty"`
	SkuId                                *string      `json:"skuId,omitempty"`
	JsonFlavor                           *string      `json:"jsonFlavor,omitempty"`
	ProductCategory                      *string      `json:"productCategory,omitempty"`
}
