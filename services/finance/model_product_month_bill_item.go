package finance

import "encoding/json"

type ProductMonthBillItem struct {
	ServiceType                     *string                 `json:"serviceType,omitempty"`
	ServiceTypeName                 *string                 `json:"serviceTypeName,omitempty"`
	ProductType                     *string                 `json:"productType,omitempty"`
	OriginPrice                     *json.Number            `json:"originPrice,omitempty"`
	PromotionPrice                  *json.Number            `json:"promotionPrice,omitempty"`
	CatalogPrice                    *json.Number            `json:"catalogPrice,omitempty"`
	FinancePrice                    *json.Number            `json:"financePrice,omitempty"`
	Cash                            *json.Number            `json:"cash,omitempty"`
	Rebate                          *json.Number            `json:"rebate,omitempty"`
	CreditCost                      *json.Number            `json:"creditCost,omitempty"`
	CreditRefund                    *json.Number            `json:"creditRefund,omitempty"`
	CreditRefundDeduct              *json.Number            `json:"creditRefundDeduct,omitempty"`
	Debt                            *json.Number            `json:"debt,omitempty"`
	NoPaidPrice                     *json.Number            `json:"noPaidPrice,omitempty"`
	CouponPrice                     *json.Number            `json:"couponPrice,omitempty"`
	DiscountCouponPrice             *json.Number            `json:"discountCouponPrice,omitempty"`
	DiscountPrice                   *json.Number            `json:"discountPrice,omitempty"`
	CashEquivalentCouponPrice       *json.Number            `json:"cashEquivalentCouponPrice,omitempty"`
	SysGold                         *json.Number            `json:"sysGold,omitempty"`
	UnconfirmPrice                  *json.Number            `json:"unconfirmPrice,omitempty"`
	DeductPrice                     *json.Number            `json:"deductPrice,omitempty"`
	DeductCash                      *json.Number            `json:"deductCash,omitempty"`
	DeductRebate                    *json.Number            `json:"deductRebate,omitempty"`
	DeductCreditCost                *json.Number            `json:"deductCreditCost,omitempty"`
	DeductCouponPrice               *json.Number            `json:"deductCouponPrice,omitempty"`
	DeductDiscountCouponPrice       *json.Number            `json:"deductDiscountCouponPrice,omitempty"`
	DeductDiscountPrice             *json.Number            `json:"deductDiscountPrice,omitempty"`
	DeductCashEquivalentCouponPrice *json.Number            `json:"deductCashEquivalentCouponPrice,omitempty"`
	SavingPlanDeductPrice           *json.Number            `json:"savingPlanDeductPrice,omitempty"`
	Items                           []*ProductMonthBillItem `json:"items,omitempty"`
}
