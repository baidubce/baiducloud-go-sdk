package finance

import "encoding/json"

type ResourceChargeItemBill struct {
	Vendor                    *string      `json:"vendor,omitempty"`
	ServiceType               *string      `json:"serviceType,omitempty"`
	ServiceTypeName           *string      `json:"serviceTypeName,omitempty"`
	ProductType               *string      `json:"productType,omitempty"`
	Region                    *string      `json:"region,omitempty"`
	InstanceId                *string      `json:"instanceId,omitempty"`
	ShortId                   *string      `json:"shortId,omitempty"`
	StartTime                 *string      `json:"startTime,omitempty"`
	EndTime                   *string      `json:"endTime,omitempty"`
	ConfigurationCH           *string      `json:"configurationCH,omitempty"`
	ChargeItem                *string      `json:"chargeItem,omitempty"`
	ChargeItemDesc            *string      `json:"chargeItemDesc,omitempty"`
	Amount                    *string      `json:"amount,omitempty"`
	AmountUnit                *string      `json:"amountUnit,omitempty"`
	DiscountAmount            *string      `json:"discountAmount,omitempty"`
	UnitPrice                 *string      `json:"unitPrice,omitempty"`
	PricingUnit               *string      `json:"pricingUnit,omitempty"`
	CatalogPrice              *json.Number `json:"catalogPrice,omitempty"`
	PromotionPrice            *json.Number `json:"promotionPrice,omitempty"`
	OriginPrice               *json.Number `json:"originPrice,omitempty"`
	FinancePrice              *json.Number `json:"financePrice,omitempty"`
	CouponPrice               *json.Number `json:"couponPrice,omitempty"`
	DiscountCouponPrice       *json.Number `json:"discountCouponPrice,omitempty"`
	DiscountPrice             *json.Number `json:"discountPrice,omitempty"`
	CashEquivalentCouponPrice *json.Number `json:"cashEquivalentCouponPrice,omitempty"`
	SysGold                   *json.Number `json:"sysGold,omitempty"`
}
