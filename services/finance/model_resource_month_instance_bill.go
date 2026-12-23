package finance

import "encoding/json"

type ResourceMonthInstanceBill struct {
	Vendor              *string      `json:"vendor,omitempty"`
	AccountId           *string      `json:"accountId,omitempty"`
	ServiceType         *string      `json:"serviceType,omitempty"`
	ServiceTypeName     *string      `json:"serviceTypeName,omitempty"`
	ProductType         *string      `json:"productType,omitempty"`
	Region              *string      `json:"region,omitempty"`
	InstanceId          *string      `json:"instanceId,omitempty"`
	OrderId             *string      `json:"orderId,omitempty"`
	OrderType           *string      `json:"orderType,omitempty"`
	OrderTypeDesc       *string      `json:"orderTypeDesc,omitempty"`
	OrderPurchaseTime   *string      `json:"orderPurchaseTime,omitempty"`
	StartTime           *string      `json:"startTime,omitempty"`
	EndTime             *string      `json:"endTime,omitempty"`
	ConfigurationCH     *string      `json:"configurationCH,omitempty"`
	Tag                 *string      `json:"tag,omitempty"`
	Duration            *string      `json:"duration,omitempty"`
	ChargeItem          *string      `json:"chargeItem,omitempty"`
	ChargeItemDesc      *string      `json:"chargeItemDesc,omitempty"`
	Amount              *string      `json:"amount,omitempty"`
	AmountUnit          *string      `json:"amountUnit,omitempty"`
	DiscountAmount      *string      `json:"discountAmount,omitempty"`
	UnitPrice           *string      `json:"unitPrice,omitempty"`
	PricingUnit         *string      `json:"pricingUnit,omitempty"`
	DiscountUnit        *string      `json:"discountUnit,omitempty"`
	Tex                 *json.Number `json:"tex,omitempty"`
	CatalogPrice        *json.Number `json:"catalogPrice,omitempty"`
	PromotionPrice      *json.Number `json:"promotionPrice,omitempty"`
	OriginPrice         *json.Number `json:"originPrice,omitempty"`
	FinancePrice        *json.Number `json:"financePrice,omitempty"`
	Cash                *json.Number `json:"cash,omitempty"`
	Rebate              *json.Number `json:"rebate,omitempty"`
	CreditCost          *json.Number `json:"creditCost,omitempty"`
	CreditRefund        *json.Number `json:"creditRefund,omitempty"`
	Debt                *json.Number `json:"debt,omitempty"`
	NoPaidPrice         *json.Number `json:"noPaidPrice,omitempty"`
	CouponPrice         *json.Number `json:"couponPrice,omitempty"`
	DiscountCouponPrice *json.Number `json:"discountCouponPrice,omitempty"`
	DiscountPrice       *json.Number `json:"discountPrice,omitempty"`
	SysGold             *json.Number `json:"sysGold,omitempty"`
	SkuId               *string      `json:"skuId,omitempty"`
	JsonFlavor          *string      `json:"jsonFlavor,omitempty"`
	ProductCategory     *string      `json:"productCategory,omitempty"`
}
