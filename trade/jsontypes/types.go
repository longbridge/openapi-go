package jsontypes

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

// Execution is execution details
type Execution struct {
	OrderId     string `json:"order_id"`
	TradeId     string `json:"trade_id"`
	Symbol      string `json:"symbol"`
	TradeDoneAt int64  `json:"trade_done_at,string"`
	Quantity    string `json:"quantity"`
	Price       string `json:"price"`
	Side        string `json:"side"`
}

// Executions has a Execution list
type Executions struct {
	Trades []*Execution `json:"trades"`
}

// AllExecutionsResponse is the response for get all executions request
type AllExecutionsResponse struct {
	HasMore bool         `json:"has_more"`
	Trades  []*Execution `json:"trades"`
}

// HistoryExecutionsResponse is the response for get history executions request.
// has_more drives client-side pagination through the `page` query parameter.
type HistoryExecutionsResponse struct {
	HasMore bool         `json:"has_more"`
	Trades  []*Execution `json:"trades"`
}

type SubmitOrderResponse struct {
	OrderId string `json:"order_id"`
}

// Orders has a Order details
type Orders struct {
	HasMore bool     `json:"has_more"`
	Orders  []*Order `json:"orders"`
}

// Order is order details
type Order struct {
	OrderId          string                `json:"order_id"`
	Status           string                `json:"status"`
	StockName        string                `json:"stock_name"`
	Quantity         string                `json:"quantity"`
	ExecutedQuantity string                `json:"executed_quantity"`
	Price            string                `json:"price"`
	ExecutedPrice    string                `json:"executed_price"`
	SubmittedAt      string                `json:"submmited_at"`
	Side             string                `json:"side"`
	Symbol           string                `json:"symbol"`
	OrderType        string                `json:"order_type"`
	LastDone         string                `json:"last_done"`
	TriggerPrice     string                `json:"trigger_price"`
	Msg              string                `json:"msg"`
	Tag              string                `json:"tag"`
	TimeInForce      string                `json:"time_in_force"`
	ExpireDate       string                `json:"expire_date"`
	UpdatedAt        string                `json:"updated_at"`
	TriggerAt        string                `json:"trigger_at"`
	TrailingAmount   string                `json:"trailing_amount"`
	TrailingPercent  string                `json:"trailing_percent"`
	LimitOffset      string                `json:"limit_offset"`
	TriggerStatus    string                `json:"trigger_status"`
	Currency         string                `json:"currency"`
	OutsideRth       string                `json:"outside_rth"`
	Remark           string                `json:"remark"`
	DelayedUntil     FlexString            `json:"delayed_until"`
	AttachedOrders   []AttachedOrderDetail `json:"attached_orders"`
	MultiLeg         *MultiLegInfo         `json:"multi_leg"`
}

// MultiLegInfo is the raw wire type for multi-leg option combination order information.
type MultiLegInfo struct {
	Strategy     string             `json:"strategy"`
	StrategyName string             `json:"strategy_name"`
	MultilegId   string             `json:"multileg_id"`
	Code         string             `json:"code"`
	Legs         []MultiLegOrderLeg `json:"legs"`
}

// MultiLegOrderLeg is the raw wire type for a single leg of a multi-leg combination order.
type MultiLegOrderLeg struct {
	Symbol            string `json:"symbol"`
	Side              string `json:"side"`
	Position          string `json:"position"`
	RatioQuantity     string `json:"ratio_quantity"`
	StrikePrice       string `json:"strike_price"`
	ExpireDate        string `json:"expire_date"`
	ContractDirection string `json:"contract_direction"`
}

// AttachedOrderDetail is the raw wire type for an attached (take-profit / stop-loss) sub-order.
type AttachedOrderDetail struct {
	OrderId             string    `json:"order_id"`
	AttachedTypeDisplay string    `json:"attached_type_display"`
	TriggerPrice        string    `json:"trigger_price"`
	Quantity            string    `json:"quantity"`
	ExecutedQty         string    `json:"executed_qty"`
	Status              string    `json:"status"`
	UpdatedAt           string    `json:"updated_at"`
	Withdrawn           bool      `json:"withdrawn"`
	Gtd                 string    `json:"gtd"`
	TimeInForce         string    `json:"time_in_force"`
	CounterId           string    `json:"counter_id"`
	TriggerStatus       string    `json:"trigger_status"`
	ExecutedAmount      string    `json:"executed_amount"`
	Tag                 string    `json:"tag"`
	SubmittedAt         string    `json:"submitted_at"`
	ExecutedPrice       string    `json:"executed_price"`
	ForceOnlyRth        string    `json:"force_only_rth"`
	Reviewed            bool      `json:"reviewed"`
	ActivateOrderType   string    `json:"activate_order_type"`
	ActivateRth         string    `json:"activate_rth"`
	SubmitPrice         string    `json:"submit_price"`
	LimitDepthLevel     FlexInt32 `json:"limit_depth_level"`
}

// AccountBalances has a AccountBalance list
type AccountBalances struct {
	List []*AccountBalance `json:"list"`
}

// AccountBalance is user account balance
type AccountBalance struct {
	TotalCash              string      `json:"total_cash"`
	MaxFinanceAmount       string      `json:"max_finance_amount"`
	RemainingFinanceAmount string      `json:"remaining_finance_amount"`
	RiskLevel              string      `json:"risk_level"`
	MarginCall             string      `json:"margin_call"`
	NetAssets              string      `json:"net_assets"`
	InitMargin             string      `json:"init_margin"`
	MaintenanceMargin      string      `json:"maintenance_margin"`
	Currency               string      `json:"currency"`
	BuyPower               string      `json:"buy_power"`
	CashInfos              []*CashInfo `json:"cash_infos"`
}

// FundPositions has a FundPosition list
type FundPositions struct {
	List []*FundPositionChannel `json:"list"`
}

// FundPositionChannel is a account channel's fund position details
type FundPositionChannel struct {
	AccountChannel string          `json:"account_channel"`
	Positions      []*FundPosition `json:"fund_info"`
}

// FundPosition is fund position details
type FundPosition struct {
	CounterID            string `json:"counter_id"`
	CurrentNetAssetValue string `json:"current_net_asset_value"`
	NetAssetValueDay     int64  `json:"net_asset_value_day,string"` // timestamp
	SymbolName           string `json:"symbol_name"`
	Currency             string `json:"currency"`
	CostNetAssetValue    string `json:"cost_net_asset_value"`
	HoldingUnits         string `json:"holding_units"`
}

// UnmarshalJSON accepts the fund identifier under either the new `counter_id`
// key or the legacy `symbol` key (which carried the ISIN) during the transition.
func (f *FundPosition) UnmarshalJSON(data []byte) error {
	type alias FundPosition
	aux := struct {
		LegacySymbol string `json:"symbol"`
		*alias
	}{alias: (*alias)(f)}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	if f.CounterID == "" {
		f.CounterID = aux.LegacySymbol
	}
	return nil
}

// StockPositions has a StockPosition list
type StockPositions struct {
	List []*StockPositionChannel `json:"list"`
}

// StockPositionChannel is a account channel's stock positions details
type StockPositionChannel struct {
	AccountChannel string           `json:"account_channel"`
	Positions      []*StockPosition `json:"stock_info"`
}

// StockPosition is user stock position details
type StockPosition struct {
	Symbol            string `json:"symbol"`
	SymbolName        string `json:"symbol_name"`
	Quantity          string `json:"quantity"`
	AvailableQuantity string `json:"available_quantity"`
	Currency          string `json:"currency"`
	CostPrice         string `json:"cost_price"`
	Market            string `json:"market"`
}

// CashFlows has a CashFlow list
type CashFlows struct {
	List []*CashFlow `json:"list"`
}

// CashFlow is cash flow details
type CashFlow struct {
	TransactionFlowName string `json:"transaction_flow_name"`
	Direction           int32  `json:"direction"`
	BusinessType        int32  `json:"business_type"`
	Balance             string `json:"balance"`
	Currency            string `json:"currency"`
	BusinessTime        string `json:"business_time"`
	Symbol              string `json:"symbol"`
	Description         string `json:"description"`
}

// CashInfo
type CashInfo struct {
	WithdrawCash  string `json:"withdraw_cash"`
	AvailableCash string `json:"available_cash"`
	FrozenCash    string `json:"frozen_cash"`
	SettlingCash  string `json:"settling_cash"`
	Currency      string `json:"currency"`
	// RedemptionCash is the redeemable cash; older responses omit it
	RedemptionCash string `json:"redemption_cash"`
}

// PushEvent is quote context callback event
type PushEvent struct {
	Event string            `json:"event"`
	Data  *PushOrderChanged `json:"data"`
}

// PushOrderChanged is order change event details
type PushOrderChanged struct {
	AccountNo        string        `json:"account_no"`
	Currency         string        `json:"currency"`
	ExecutedPrice    string        `json:"executed_price"`
	ExecutedQuantity string        `json:"executed_quantity"`
	LastPrice        string        `json:"last_price"`
	LastShare        string        `json:"last_share"`
	LimitOffset      string        `json:"limit_offset"`
	Msg              string        `json:"msg"`
	OrderId          string        `json:"order_id"`
	OrderType        string        `json:"order_type"`
	Side             string        `json:"side"`
	Status           string        `json:"status"`
	StockName        string        `json:"stock_name"`
	SubmittedAt      string        `json:"submitted_at"`
	Price            string        `json:"submitted_price"`
	Quantity         string        `json:"submitted_quantity"`
	Symbol           string        `json:"symbol"`
	Tag              string        `json:"tag"`
	TrailingAmount   string        `json:"trailing_amount"`
	TrailingPercent  string        `json:"trailing_percent"`
	TriggerAt        string        `json:"trigger_at"`
	TriggerPrice     string        `json:"trigger_price"`
	TriggerStatus    string        `json:"trigger_status"`
	UpdatedAt        string        `json:"updated_at"`
	Remark           string        `json:"remark"`
	MultiLeg         *MultiLegInfo `json:"multi_leg"`
}

type ReplaceOrder struct {
	OrderId         string                 `json:"order_id"`
	Quantity        uint64                 `json:"quantity,string"`
	Price           string                 `json:"price"`
	TriggerPrice    string                 `json:"trigger_price,omitempty"`
	LimitOffset     string                 `json:"limit_offset,omitempty"`
	TrailingAmount  string                 `json:"trailing_ammount,omitempty"`
	TrailingPercent string                 `json:"trailing_percent,omitempty"`
	Remark          string                 `json:"remark"`
	AttachedParams  *ReplaceAttachedParams `json:"attached_params,omitempty"`
	DelayedUntil    int64                  `json:"delayed_until,omitempty"`
}

type SubmitOrder struct {
	Symbol            string                `json:"symbol"`
	OrderType         string                `json:"order_type"`
	Side              string                `json:"side"`
	SubmittedQuantity uint64                `json:"submitted_quantity,string"`
	SubmittedPrice    string                `json:"submitted_price,omitempty"`
	TriggerPrice      string                `json:"trigger_price,omitempty"`
	LimitOffset       string                `json:"limit_offset,omitempty"`
	TrailingAmount    string                `json:"trailing_amount,omitempty"`
	TrailingPercent   string                `json:"trailing_percent,omitempty"`
	ExpireDate        string                `json:"expire_date,omitempty"`
	OutsideRTH        string                `json:"outside_rth,omitempty"`
	Remark            string                `json:"remark,omitempty"`
	TimeInForce       string                `json:"time_in_force"`
	AttachedParams    *SubmitAttachedParams `json:"attached_params,omitempty"`
	DelayedUntil      int64                 `json:"delayed_until,omitempty"`
}

// SubmitMultiLegOrder is the raw wire type for a multi-leg option combination order submission.
type SubmitMultiLegOrder struct {
	Side              string                   `json:"side"`
	OrderType         string                   `json:"order_type"`
	SubmittedQuantity string                   `json:"submitted_quantity"`
	Strategy          string                   `json:"strategy"`
	Legs              []SubmitMultiLegOrderLeg `json:"legs"`
	SubmittedPrice    string                   `json:"submitted_price,omitempty"`
	Remark            string                   `json:"remark,omitempty"`
	ClientRequestId   string                   `json:"client_request_id,omitempty"`
	DelayedUntil      int64                    `json:"delayed_until,omitempty"`
}

// SubmitMultiLegOrderLeg is the raw wire type for a single leg of a multi-leg order submission.
type SubmitMultiLegOrderLeg struct {
	Symbol        string `json:"symbol"`
	RatioQuantity string `json:"ratio_quantity"`
}

// EstimateMultiLegAvailableQuantity is the raw wire type for the multi-leg
// estimate request body.
type EstimateMultiLegAvailableQuantity struct {
	Side              string                     `json:"side"`
	OrderType         string                     `json:"order_type"`
	SubmittedQuantity string                     `json:"submitted_quantity"`
	Strategy          string                     `json:"strategy"`
	Legs              []EstimateMultiLegOrderLeg `json:"legs"`
	SubmittedPrice    string                     `json:"submitted_price,omitempty"`
}

// EstimateMultiLegOrderLeg is the raw wire type for a single leg of the estimate.
type EstimateMultiLegOrderLeg struct {
	Symbol string `json:"symbol"`
	Side   string `json:"side,omitempty"`
}

// EstimateMultiLegAvailableQuantityResponse is the raw wire type for the
// multi-leg estimate response.
type EstimateMultiLegAvailableQuantityResponse struct {
	MaxOpenQty              string `json:"max_open_qty"`
	UnitMargin              string `json:"unit_margin"`
	InitialMarginChange     string `json:"initial_margin_change"`
	MaintenanceMarginChange string `json:"maintenance_margin_change"`
}

// SubmitAttachedParams is the raw wire type for attached order (take-profit / stop-loss) parameters on submit.
type SubmitAttachedParams struct {
	AttachedOrderType      string `json:"attached_order_type"`
	ProfitTakerPrice       string `json:"profit_taker_price,omitempty"`
	StopLossPrice          string `json:"stop_loss_price,omitempty"`
	TimeInForce            string `json:"time_in_force,omitempty"`
	ExpireTime             int64  `json:"expire_time,omitempty"`
	ActivateOrderType      string `json:"activate_order_type,omitempty"`
	ProfitTakerSubmitPrice string `json:"profit_taker_submit_price,omitempty"`
	StopLossSubmitPrice    string `json:"stop_loss_submit_price,omitempty"`
	ActivateRTH            string `json:"activate_rth,omitempty"`
	ProfitTakerDepthLevel  int32  `json:"profit_taker_depth_level,omitempty"`
	StopLossDepthLevel     int32  `json:"stop_loss_depth_level,omitempty"`
}

// ReplaceAttachedParams is the raw wire type for attached order (take-profit / stop-loss) parameters on replace.
type ReplaceAttachedParams struct {
	AttachedOrderType      string `json:"attached_order_type"`
	ProfitTakerPrice       string `json:"profit_taker_price,omitempty"`
	StopLossPrice          string `json:"stop_loss_price,omitempty"`
	TimeInForce            string `json:"time_in_force,omitempty"`
	ExpireTime             int64  `json:"expire_time,omitempty"`
	ProfitTakerId          int64  `json:"profit_taker_id,omitempty"`
	StopLossId             int64  `json:"stop_loss_id,omitempty"`
	CancelAllAttached      bool   `json:"cancel_all_attached,omitempty"`
	MainId                 int64  `json:"main_id,omitempty"`
	Quantity               string `json:"quantity,omitempty"`
	MarketPrice            string `json:"market_price,omitempty"`
	ActivateOrderType      string `json:"activate_order_type,omitempty"`
	ProfitTakerSubmitPrice string `json:"profit_taker_submit_price,omitempty"`
	StopLossSubmitPrice    string `json:"stop_loss_submit_price,omitempty"`
	ActivateRTH            string `json:"activate_rth,omitempty"`
	ProfitTakerDepthLevel  int32  `json:"profit_taker_depth_level,omitempty"`
	StopLossDepthLevel     int32  `json:"stop_loss_depth_level,omitempty"`
}

type MarginRatio struct {
	ImFactor string `json:"im_factor,omitempty"`
	MmFactor string `json:"mm_factor,omitempty"`
	FmFactor string `json:"fm_factor,omitempty"`
}

type OrderChargeItem struct {
	Code string           `json:"code"`
	Name string           `json:"name"`
	Fees []OrderChargeFee `json:"fees"`
}

type OrderChargeDetail struct {
	TotalAmount string            `json:"total_amount"`
	Currency    string            `json:"currency"`
	Items       []OrderChargeItem `json:"items"`
}

type OrderChargeFee struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Amount   string `json:"amount"`
	Currency string `json:"currency"`
}

type OrderHistoryDetail struct {
	// Executed price for executed orders, submitted price for expired,
	// canceled, rejected orders, etc.
	Price string `json:"price"`
	// Executed quantity for executed orders, remaining quantity for expired,
	// canceled, rejected orders, etc.
	Quantity string `json:"quantity"`
	Status   string `json:"status"`
	Msg      string `json:"msg"`  // Execution or error message
	Time     string `json:"time"` // Occurrence time
}

// OrderDetail is for get order detail response
type OrderDetail struct {
	OrderId                  string                `json:"order_id"`
	Status                   string                `json:"status"`
	StockName                string                `json:"stock_name"`
	Quantity                 string                `json:"quantity"` // Submitted quantity
	ExecutedQuantity         string                `json:"executed_quantity"`
	Price                    string                `json:"price"` // Submitted price
	ExecutedPrice            string                `json:"executed_price"`
	SubmittedAt              string                `json:"submitted_at"`
	Side                     string                `json:"side"` // Order side
	Symbol                   string                `json:"symbol"`
	OrderType                string                `json:"order_type"`
	LastDone                 string                `json:"last_done"`
	TriggerPrice             string                `json:"trigger_price"`
	Msg                      string                `json:"msg"` // Rejected Message or remark
	Tag                      string                `json:"tag"`
	TimeInForce              string                `json:"time_in_force"`
	ExpireDate               string                `json:"expire_date"`
	UpdatedAt                string                `json:"updated_at"`
	TriggerAt                string                `json:"trigger_at"` // Conditional order trigger time
	TrailingAmount           string                `json:"trailing_amount"`
	TrailingPercent          string                `json:"trailing_precent"`
	LimitOffset              string                `json:"limit_offset"`
	TriggerStatus            string                `json:"trigger_status"`
	Currency                 string                `json:"currency"`
	OutsideRth               string                `json:"outside_rth"` // Enable or disable outside regular trading hours
	Remark                   string                `json:"remark"`
	DelayedUntil             FlexString            `json:"delayed_until"` // Time-condition submit time (unix timestamp seconds), "0" (or empty if the server omits the field) when not a time-condition order
	FreeStatus               string                `json:"free_status"`
	FreeAmount               string                `json:"free_amount"`
	FreeCurrency             string                `json:"free_currency"`
	DeductionsStatus         string                `json:"deductions_status"`
	DeductionsAmount         string                `json:"deductions_amount"`
	DeductionsCurrency       string                `json:"deductions_currency"`
	PlatformDeductedStatus   string                `json:"platform_deducted_status"`
	PlatformDeductedAmount   string                `json:"platform_deducted_amount"`
	PlatformDeductedCurrency string                `json:"platform_deducted_currency"`
	History                  []OrderHistoryDetail  `json:"history"`
	ChargeDetail             *OrderChargeDetail    `json:"charge_detail"`
	AttachedOrders           []AttachedOrderDetail `json:"attached_orders"`
	MultiLeg                 *MultiLegInfo         `json:"multi_leg"`
}

// EstimateMaxPurchaseQuantity is response for estimate maximum purchase quantity
type EstimateMaxPurchaseQuantityResponse struct {
	CashMaxQty   string `json:"cash_max_qty"`   // Cash available quantity
	MarginMaxQty string `json:"margin_max_qty"` // Margin available quantity
}

// FlexString is a string field that also accepts a JSON number (kept as its
// literal text) or null (left empty); booleans, objects and arrays are ignored.
// It keeps a server-side type change in a newly added field from failing the
// whole response.
type FlexString string

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexString) UnmarshalJSON(data []byte) error {
	var v interface{}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return err
	}
	switch v := v.(type) {
	case string:
		*f = FlexString(v)
	case json.Number:
		*f = FlexString(v.String())
	default:
		*f = ""
	}
	return nil
}

// FlexInt64 is an int64 field that also accepts a numeric string (proto3 JSON
// encodes int64 as a string); null or an unparsable value (including a float)
// is left as 0, so a server-side type change cannot fail the whole response.
type FlexInt64 int64

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexInt64) UnmarshalJSON(data []byte) error {
	var s FlexString
	if err := s.UnmarshalJSON(data); err != nil {
		return err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(s)), 10, 64)
	if err != nil {
		v = 0
	}
	*f = FlexInt64(v)
	return nil
}

// FlexInt32 is an int32 field that also accepts a numeric string; null or an
// unparsable value is left as 0, so a server-side type change in a newly added
// field cannot fail the whole response.
type FlexInt32 int32

// UnmarshalJSON implements json.Unmarshaler.
func (f *FlexInt32) UnmarshalJSON(data []byte) error {
	var s FlexString
	if err := s.UnmarshalJSON(data); err != nil {
		return err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(string(s)), 10, 32)
	if err != nil {
		v = 0
	}
	*f = FlexInt32(v)
	return nil
}
