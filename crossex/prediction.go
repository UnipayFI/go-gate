package crossex

import (
	"context"
	"strconv"
	"time"

	"github.com/UnipayFI/go-gate/v4/request"
	"github.com/shopspring/decimal"
)

// QueryPredictionSymbolsService -- GET /api/v4/crossex/prediction/rule/symbols (private)
//
// Lists prediction market trading rules: market question, outcome names, asset
// IDs, trading increments and minimum order requirements. Use the full symbol
// returned here when placing an order. Rate limit: 200 requests per 10 seconds.
// Note: although documented as unauthenticated, Gate's live API gateway
// requires signed requests for all /api/v4/crossex/* routes.
type QueryPredictionSymbolsService struct {
	c      *CrossexClient
	params map[string]string
}

func (c *CrossexClient) NewQueryPredictionSymbolsService() *QueryPredictionSymbolsService {
	return &QueryPredictionSymbolsService{c: c, params: map[string]string{}}
}

// SetSymbols narrows the result to a comma-separated list of market symbols.
// Omit to return all markets.
func (s *QueryPredictionSymbolsService) SetSymbols(symbols string) *QueryPredictionSymbolsService {
	s.params["symbols"] = symbols
	return s
}

func (s *QueryPredictionSymbolsService) Do(ctx context.Context) ([]CrossexPredictionSymbol, error) {
	req := request.Get(ctx, s.c, "/api/v4/crossex/prediction/rule/symbols", s.params).WithSign()
	resp, err := request.Do[[]CrossexPredictionSymbol](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// CrossexPredictionSymbol is the trading rule and metadata for a single
// prediction market. start_time and end_time are millisecond Unix timestamps.
type CrossexPredictionSymbol struct {
	Symbol       string          `json:"symbol"`
	ExchangeType string          `json:"exchange_type"`
	MarketID     string          `json:"market_id"`
	Title        string          `json:"title"`
	Question     string          `json:"question"`
	Slug         string          `json:"slug"`
	YesOutcome   string          `json:"yes_outcome"`
	NoOutcome    string          `json:"no_outcome"`
	YesAssetID   string          `json:"yes_asset_id"`
	NoAssetID    string          `json:"no_asset_id"`
	State        string          `json:"state"`
	MinSize      decimal.Decimal `json:"min_size"`
	MinNotional  decimal.Decimal `json:"min_notional"`
	LotSize      decimal.Decimal `json:"lot_size"`
	TickSize     decimal.Decimal `json:"tick_size"`
	TakerRate    decimal.Decimal `json:"taker_rate"`
	MakerRate    decimal.Decimal `json:"maker_rate"`
	FeeType      string          `json:"fee_type"`
	StartTime    time.Time       `json:"start_time,format:unixmilli"`
	EndTime      time.Time       `json:"end_time,format:unixmilli"`
}

// CreatePredictionOrderService -- POST /api/v4/crossex/prediction/orders (private)
//
// Places a prediction market limit or market order. Prediction markets are
// quoted in USDC: outcome is YES or NO (corresponding to yes_outcome and
// no_outcome in the trading rules), side is BUY or SELL, and timeInForce is GTC
// or POC for limit orders and IOC or FOK for market orders. For a limit order,
// specify qty and price (order value must be at least min_notional). For a
// market buy, specify the USDC amount in quote_qty. For a market sell, specify
// the number of shares in qty. Rate limit: 100 requests per 10 seconds.
type CreatePredictionOrderService struct {
	c    *CrossexClient
	body map[string]any
}

func (c *CrossexClient) NewCreatePredictionOrderService(symbol, outcome, side, timeInForce string) *CreatePredictionOrderService {
	return &CreatePredictionOrderService{c: c, body: map[string]any{
		"symbol":        symbol,
		"outcome":       outcome,
		"side":          side,
		"time_in_force": timeInForce,
	}}
}

// SetType sets the order type (LIMIT default, or MARKET).
func (s *CreatePredictionOrderService) SetType(orderType string) *CreatePredictionOrderService {
	s.body["type"] = orderType
	return s
}

// SetQty sets the number of shares. Required for limit orders and market sells;
// ignored for market buys.
func (s *CreatePredictionOrderService) SetQty(qty decimal.Decimal) *CreatePredictionOrderService {
	s.body["qty"] = qty.String()
	return s
}

// SetQuoteQty sets the USDC amount required for market buys.
func (s *CreatePredictionOrderService) SetQuoteQty(quoteQty decimal.Decimal) *CreatePredictionOrderService {
	s.body["quote_qty"] = quoteQty.String()
	return s
}

// SetPrice sets the limit price per share (0 < price < 1, multiple of
// tick_size). Required for limit orders; ignored for market orders.
func (s *CreatePredictionOrderService) SetPrice(price decimal.Decimal) *CreatePredictionOrderService {
	s.body["price"] = price.String()
	return s
}

// SetText attaches a client order ID (max 64 chars, ASCII letters, digits, '_'
// and '-'). Leave blank to use the system order ID.
func (s *CreatePredictionOrderService) SetText(text string) *CreatePredictionOrderService {
	s.body["text"] = text
	return s
}

func (s *CreatePredictionOrderService) Do(ctx context.Context) (*CrossexOrderResult, error) {
	req := request.Post(ctx, s.c, "/api/v4/crossex/prediction/orders", s.body).WithSign()
	return request.Do[CrossexOrderResult](req)
}

// GetPredictionOrderService -- GET /api/v4/crossex/prediction/orders/{order_id} (private)
//
// Looks up an open or historical prediction market order by system order ID or
// client order ID (text). Rate limit: 200 requests per 10 seconds.
type GetPredictionOrderService struct {
	c       *CrossexClient
	orderID string
}

func (c *CrossexClient) NewGetPredictionOrderService(orderID string) *GetPredictionOrderService {
	return &GetPredictionOrderService{c: c, orderID: orderID}
}

func (s *GetPredictionOrderService) Do(ctx context.Context) (*CrossexPredictionOrder, error) {
	req := request.Get(ctx, s.c, "/api/v4/crossex/prediction/orders/"+s.orderID).WithSign()
	return request.Do[CrossexPredictionOrder](req)
}

// CancelPredictionOrderService -- DELETE /api/v4/crossex/prediction/orders/{order_id} (private)
//
// Cancels a prediction market order that has not reached a final state, by
// system order ID or client order ID (text). Rate limit: 100 requests per 10
// seconds.
type CancelPredictionOrderService struct {
	c       *CrossexClient
	orderID string
}

func (c *CrossexClient) NewCancelPredictionOrderService(orderID string) *CancelPredictionOrderService {
	return &CancelPredictionOrderService{c: c, orderID: orderID}
}

func (s *CancelPredictionOrderService) Do(ctx context.Context) (*CrossexOrderResult, error) {
	req := request.Delete(ctx, s.c, "/api/v4/crossex/prediction/orders/"+s.orderID).WithSign()
	return request.Do[CrossexOrderResult](req)
}

// ListPredictionOpenOrdersService -- GET /api/v4/crossex/prediction/open_orders (private)
//
// Returns prediction market orders that have not reached a final state. Rate
// limit: 200 requests per 10 seconds.
type ListPredictionOpenOrdersService struct {
	c      *CrossexClient
	params map[string]string
}

func (c *CrossexClient) NewListPredictionOpenOrdersService() *ListPredictionOpenOrdersService {
	return &ListPredictionOpenOrdersService{c: c, params: map[string]string{}}
}

// SetSymbol narrows the result to a single market symbol (e.g. POLYMARKET_123456).
func (s *ListPredictionOpenOrdersService) SetSymbol(symbol string) *ListPredictionOpenOrdersService {
	s.params["symbol"] = symbol
	return s
}

// SetExchangeType narrows the result to a single venue (e.g. POLYMARKET).
func (s *ListPredictionOpenOrdersService) SetExchangeType(exchangeType string) *ListPredictionOpenOrdersService {
	s.params["exchange_type"] = exchangeType
	return s
}

func (s *ListPredictionOpenOrdersService) Do(ctx context.Context) ([]CrossexPredictionOrder, error) {
	req := request.Get(ctx, s.c, "/api/v4/crossex/prediction/open_orders", s.params).WithSign()
	resp, err := request.Do[[]CrossexPredictionOrder](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// ListPredictionHistoryOrdersService -- GET /api/v4/crossex/prediction/history_orders (private)
//
// Returns historical prediction market orders, sorted by creation time newest
// first. The earliest allowed time is 2025-01-01 00:00:00 UTC. Rate limit: 200
// requests per 10 seconds.
type ListPredictionHistoryOrdersService struct {
	c      *CrossexClient
	params map[string]string
}

func (c *CrossexClient) NewListPredictionHistoryOrdersService() *ListPredictionHistoryOrdersService {
	return &ListPredictionHistoryOrdersService{c: c, params: map[string]string{}}
}

// SetSymbol narrows the result to a single market symbol (e.g. POLYMARKET_123456).
func (s *ListPredictionHistoryOrdersService) SetSymbol(symbol string) *ListPredictionHistoryOrdersService {
	s.params["symbol"] = symbol
	return s
}

// SetOrderID filters by exact system order ID.
func (s *ListPredictionHistoryOrdersService) SetOrderID(orderID int64) *ListPredictionHistoryOrdersService {
	s.params["order_id"] = strconv.FormatInt(orderID, 10)
	return s
}

// SetText filters by exact user-defined order ID (text).
func (s *ListPredictionHistoryOrdersService) SetText(text string) *ListPredictionHistoryOrdersService {
	s.params["text"] = text
	return s
}

// SetAttributes filters by comma-separated order attributes (COMMON for regular
// orders, PREDICTION_SETTLEMENT for settlement orders).
func (s *ListPredictionHistoryOrdersService) SetAttributes(attributes string) *ListPredictionHistoryOrdersService {
	s.params["attributes"] = attributes
	return s
}

// SetFrom sets the inclusive start time (millisecond precision).
func (s *ListPredictionHistoryOrdersService) SetFrom(from time.Time) *ListPredictionHistoryOrdersService {
	s.params["from"] = strconv.FormatInt(from.UnixMilli(), 10)
	return s
}

// SetTo sets the inclusive end time (millisecond precision).
func (s *ListPredictionHistoryOrdersService) SetTo(to time.Time) *ListPredictionHistoryOrdersService {
	s.params["to"] = strconv.FormatInt(to.UnixMilli(), 10)
	return s
}

// SetPage selects the result page, starting from 1.
func (s *ListPredictionHistoryOrdersService) SetPage(page int) *ListPredictionHistoryOrdersService {
	s.params["page"] = strconv.Itoa(page)
	return s
}

// SetLimit caps the number of records returned per page.
func (s *ListPredictionHistoryOrdersService) SetLimit(limit int) *ListPredictionHistoryOrdersService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *ListPredictionHistoryOrdersService) Do(ctx context.Context) ([]CrossexPredictionOrder, error) {
	req := request.Get(ctx, s.c, "/api/v4/crossex/prediction/history_orders", s.params).WithSign()
	resp, err := request.Do[[]CrossexPredictionOrder](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// CrossexPredictionOrder is a prediction market order and its execution state.
// State is one of NEW, OPEN, PARTIALLY_FILLED, FILLED, CANCELLED, REJECT or
// FAIL; Attribute is COMMON or PREDICTION_SETTLEMENT. create_time and
// update_time are millisecond Unix timestamps.
type CrossexPredictionOrder struct {
	UserID             int64           `json:"user_id"`
	OrderID            int64           `json:"order_id"`
	Text               string          `json:"text"`
	Symbol             string          `json:"symbol"`
	Outcome            string          `json:"outcome"`
	Side               string          `json:"side"`
	Type               string          `json:"type"`
	Attribute          string          `json:"attribute"`
	Qty                decimal.Decimal `json:"qty"`
	QuoteQty           decimal.Decimal `json:"quote_qty"`
	Price              decimal.Decimal `json:"price"`
	ExecutedQty        decimal.Decimal `json:"executed_qty"`
	ExecutedAvgPrice   decimal.Decimal `json:"executed_avg_price"`
	ExecutedAmount     decimal.Decimal `json:"executed_amount"`
	TimeInForce        string          `json:"time_in_force"`
	State              string          `json:"state"`
	Reason             string          `json:"reason"`
	LastExecutedQty    decimal.Decimal `json:"last_executed_qty"`
	LastExecutedPrice  decimal.Decimal `json:"last_executed_price"`
	LastExecutedAmount decimal.Decimal `json:"last_executed_amount"`
	Fee                decimal.Decimal `json:"fee"`
	FeeCoin            string          `json:"fee_coin"`
	CreateTime         time.Time       `json:"create_time,format:unixmilli"`
	UpdateTime         time.Time       `json:"update_time,format:unixmilli"`
}

// ListPredictionHistoryTradesService -- GET /api/v4/crossex/prediction/history_trades (private)
//
// Returns prediction market trade fills, sorted by creation time newest first.
// The earliest allowed time is 2025-01-01 00:00:00 UTC. Rate limit: 200
// requests per 10 seconds.
type ListPredictionHistoryTradesService struct {
	c      *CrossexClient
	params map[string]string
}

func (c *CrossexClient) NewListPredictionHistoryTradesService() *ListPredictionHistoryTradesService {
	return &ListPredictionHistoryTradesService{c: c, params: map[string]string{}}
}

// SetSymbol narrows the result to a single market symbol (e.g. POLYMARKET_123456).
func (s *ListPredictionHistoryTradesService) SetSymbol(symbol string) *ListPredictionHistoryTradesService {
	s.params["symbol"] = symbol
	return s
}

// SetOrderID filters fills to the specified system order ID.
func (s *ListPredictionHistoryTradesService) SetOrderID(orderID int64) *ListPredictionHistoryTradesService {
	s.params["order_id"] = strconv.FormatInt(orderID, 10)
	return s
}

// SetFrom sets the inclusive start time (millisecond precision).
func (s *ListPredictionHistoryTradesService) SetFrom(from time.Time) *ListPredictionHistoryTradesService {
	s.params["from"] = strconv.FormatInt(from.UnixMilli(), 10)
	return s
}

// SetTo sets the inclusive end time (millisecond precision).
func (s *ListPredictionHistoryTradesService) SetTo(to time.Time) *ListPredictionHistoryTradesService {
	s.params["to"] = strconv.FormatInt(to.UnixMilli(), 10)
	return s
}

// SetPage selects the result page, starting from 1.
func (s *ListPredictionHistoryTradesService) SetPage(page int) *ListPredictionHistoryTradesService {
	s.params["page"] = strconv.Itoa(page)
	return s
}

// SetLimit caps the number of records returned per page.
func (s *ListPredictionHistoryTradesService) SetLimit(limit int) *ListPredictionHistoryTradesService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *ListPredictionHistoryTradesService) Do(ctx context.Context) ([]CrossexPredictionTrade, error) {
	req := request.Get(ctx, s.c, "/api/v4/crossex/prediction/history_trades", s.params).WithSign()
	resp, err := request.Do[[]CrossexPredictionTrade](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// CrossexPredictionTrade is one prediction market trade fill. MatchRole is
// MAKER or TAKER. create_time is a millisecond Unix timestamp.
type CrossexPredictionTrade struct {
	UserID        int64           `json:"user_id"`
	TransactionID int64           `json:"transaction_id"`
	OrderID       int64           `json:"order_id"`
	Text          string          `json:"text"`
	ExchangeType  string          `json:"exchange_type"`
	Symbol        string          `json:"symbol"`
	Outcome       string          `json:"outcome"`
	Side          string          `json:"side"`
	Qty           decimal.Decimal `json:"qty"`
	Price         decimal.Decimal `json:"price"`
	FeeCoin       string          `json:"fee_coin"`
	Fee           decimal.Decimal `json:"fee"`
	FeeRate       decimal.Decimal `json:"fee_rate"`
	MatchRole     string          `json:"match_role"`
	RPnL          decimal.Decimal `json:"rpnl"`
	CreateTime    time.Time       `json:"create_time,format:unixmilli"`
}

// ListPredictionPositionsService -- GET /api/v4/crossex/prediction/positions (private)
//
// Returns current prediction market positions with a positive share balance,
// sorted by creation time newest first. Rate limit: 200 requests per 10
// seconds.
type ListPredictionPositionsService struct {
	c      *CrossexClient
	params map[string]string
}

func (c *CrossexClient) NewListPredictionPositionsService() *ListPredictionPositionsService {
	return &ListPredictionPositionsService{c: c, params: map[string]string{}}
}

// SetSymbol narrows the result to a single market symbol (e.g. POLYMARKET_123456).
func (s *ListPredictionPositionsService) SetSymbol(symbol string) *ListPredictionPositionsService {
	s.params["symbol"] = symbol
	return s
}

// SetExchangeType narrows the result to a single venue (e.g. POLYMARKET).
func (s *ListPredictionPositionsService) SetExchangeType(exchangeType string) *ListPredictionPositionsService {
	s.params["exchange_type"] = exchangeType
	return s
}

func (s *ListPredictionPositionsService) Do(ctx context.Context) ([]CrossexPredictionPosition, error) {
	req := request.Get(ctx, s.c, "/api/v4/crossex/prediction/positions", s.params).WithSign()
	resp, err := request.Do[[]CrossexPredictionPosition](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// CrossexPredictionPosition is one open prediction market position. create_time
// and update_time are millisecond Unix timestamps.
type CrossexPredictionPosition struct {
	PositionID     int64           `json:"position_id"`
	UserID         int64           `json:"user_id"`
	Symbol         string          `json:"symbol"`
	Outcome        string          `json:"outcome"`
	AssetID        string          `json:"asset_id"`
	PositionQty    decimal.Decimal `json:"position_qty"`
	PositionValue  decimal.Decimal `json:"position_value"`
	UPnL           decimal.Decimal `json:"upnl"`
	UPnLRate       decimal.Decimal `json:"upnl_rate"`
	EntryPrice     decimal.Decimal `json:"entry_price"`
	LastPrice      decimal.Decimal `json:"last_price"`
	Fee            decimal.Decimal `json:"fee"`
	ClosedPnL      decimal.Decimal `json:"closed_pnl"`
	ClosedPnLRate  decimal.Decimal `json:"closed_pnl_rate"`
	ClosedAvgPrice decimal.Decimal `json:"closed_avg_price"`
	MaxPositionQty decimal.Decimal `json:"max_position_qty"`
	ClosedQty      decimal.Decimal `json:"closed_qty"`
	ClosedValue    decimal.Decimal `json:"closed_value"`
	CreateTime     time.Time       `json:"create_time,format:unixmilli"`
	UpdateTime     time.Time       `json:"update_time,format:unixmilli"`
}

// ListPredictionHistoryPositionsService -- GET /api/v4/crossex/prediction/history_positions (private)
//
// Returns records of partial and full prediction market position closures,
// sorted by creation time newest first. The earliest allowed time is
// 2025-01-01 00:00:00 UTC. Rate limit: 200 requests per 10 seconds.
type ListPredictionHistoryPositionsService struct {
	c      *CrossexClient
	params map[string]string
}

func (c *CrossexClient) NewListPredictionHistoryPositionsService() *ListPredictionHistoryPositionsService {
	return &ListPredictionHistoryPositionsService{c: c, params: map[string]string{}}
}

// SetSymbol narrows the result to a single market symbol (e.g. POLYMARKET_123456).
func (s *ListPredictionHistoryPositionsService) SetSymbol(symbol string) *ListPredictionHistoryPositionsService {
	s.params["symbol"] = symbol
	return s
}

// SetFrom sets the inclusive start time (millisecond precision).
func (s *ListPredictionHistoryPositionsService) SetFrom(from time.Time) *ListPredictionHistoryPositionsService {
	s.params["from"] = strconv.FormatInt(from.UnixMilli(), 10)
	return s
}

// SetTo sets the inclusive end time (millisecond precision).
func (s *ListPredictionHistoryPositionsService) SetTo(to time.Time) *ListPredictionHistoryPositionsService {
	s.params["to"] = strconv.FormatInt(to.UnixMilli(), 10)
	return s
}

// SetPage selects the result page, starting from 1.
func (s *ListPredictionHistoryPositionsService) SetPage(page int) *ListPredictionHistoryPositionsService {
	s.params["page"] = strconv.Itoa(page)
	return s
}

// SetLimit caps the number of records returned per page.
func (s *ListPredictionHistoryPositionsService) SetLimit(limit int) *ListPredictionHistoryPositionsService {
	s.params["limit"] = strconv.Itoa(limit)
	return s
}

func (s *ListPredictionHistoryPositionsService) Do(ctx context.Context) ([]CrossexPredictionHistoricalPosition, error) {
	req := request.Get(ctx, s.c, "/api/v4/crossex/prediction/history_positions", s.params).WithSign()
	resp, err := request.Do[[]CrossexPredictionHistoricalPosition](req)
	if err != nil {
		return nil, err
	}
	return *resp, nil
}

// CrossexPredictionHistoricalPosition is one partial or full prediction market
// position closure record. ClosedType is PARTIAL_CLOSED or COMPLETE_CLOSED.
// create_time and update_time are millisecond Unix timestamps.
type CrossexPredictionHistoricalPosition struct {
	UserID         int64           `json:"user_id"`
	PositionID     int64           `json:"position_id"`
	Symbol         string          `json:"symbol"`
	Outcome        string          `json:"outcome"`
	ClosedType     string          `json:"closed_type"`
	ClosedPnL      decimal.Decimal `json:"closed_pnl"`
	ClosedPnLRate  decimal.Decimal `json:"closed_pnl_rate"`
	OpenAvgPrice   decimal.Decimal `json:"open_avg_price"`
	ClosedAvgPrice decimal.Decimal `json:"closed_avg_price"`
	MaxPositionQty decimal.Decimal `json:"max_position_qty"`
	ClosedQty      decimal.Decimal `json:"closed_qty"`
	Fee            decimal.Decimal `json:"fee"`
	CreateTime     time.Time       `json:"create_time,format:unixmilli"`
	UpdateTime     time.Time       `json:"update_time,format:unixmilli"`
	ClosedValue    decimal.Decimal `json:"closed_value"`
}
