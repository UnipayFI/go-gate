package spot

import (
	"slices"
	"testing"

	"github.com/UnipayFI/go-gate/v4/common"
	"github.com/shopspring/decimal"
)

func TestTradeBaseFields(t *testing.T) {
	var pair CurrencyPair
	if err := common.JSONUnmarshal([]byte(`{
		"id": "AAPL_USD",
		"base": "AAPL",
		"quote": "USD",
		"trade_bases": ["AAPLON", "AAPLX"],
		"trade_quotes": ["USDC", "USD"]
	}`), &pair); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pair.TradeBases, []string{"AAPLON", "AAPLX"}) {
		t.Errorf("pair.TradeBases=%v, want [AAPLON AAPLX]", pair.TradeBases)
	}

	var nullPair CurrencyPair
	if err := common.JSONUnmarshal([]byte(`{
		"id": "BTC_USDT",
		"trade_bases": null,
		"trade_quotes": null
	}`), &nullPair); err != nil {
		t.Fatal(err)
	}
	if len(nullPair.TradeBases) != 0 {
		t.Errorf("nullPair.TradeBases=%v, want empty", nullPair.TradeBases)
	}

	var order Order
	if err := common.JSONUnmarshal([]byte(`{
		"id": "123",
		"currency_pair": "AAPL_USD",
		"trade_base": "AAPLX",
		"trade_quote": "USDC",
		"status": "open"
	}`), &order); err != nil {
		t.Fatal(err)
	}
	if order.TradeBase != "AAPLX" || order.TradeQuote != "USDC" {
		t.Errorf("order trade_base=%q trade_quote=%q", order.TradeBase, order.TradeQuote)
	}

	var open OpenOrders
	if err := common.JSONUnmarshal([]byte(`{
		"currency_pair": "AAPL_USD",
		"total": 1,
		"orders": [{"id": "123", "currency_pair": "AAPL_USD", "trade_base": "AAPLON"}]
	}`), &open); err != nil {
		t.Fatal(err)
	}
	if len(open.Orders) != 1 || open.Orders[0].TradeBase != "AAPLON" {
		t.Errorf("open orders=%+v", open.Orders)
	}

	var batch BatchOrderResult
	if err := common.JSONUnmarshal([]byte(`{
		"id": "124",
		"currency_pair": "AAPL_USD",
		"trade_base": "AAPLX",
		"succeeded": true
	}`), &batch); err != nil {
		t.Fatal(err)
	}
	if batch.TradeBase != "AAPLX" {
		t.Errorf("batch.TradeBase=%q, want AAPLX", batch.TradeBase)
	}

	var liq CrossLiquidateOrder
	if err := common.JSONUnmarshal([]byte(`{
		"id": "125",
		"currency_pair": "AAPL_USD",
		"trade_base": "AAPLX"
	}`), &liq); err != nil {
		t.Fatal(err)
	}
	if liq.TradeBase != "AAPLX" {
		t.Errorf("liq.TradeBase=%q, want AAPLX", liq.TradeBase)
	}

	var mt MarketTrade
	if err := common.JSONUnmarshal([]byte(`{
		"id": "1",
		"currency_pair": "AAPL_USD",
		"trade_base": "AAPLX",
		"trade_quote": "USDC"
	}`), &mt); err != nil {
		t.Fatal(err)
	}
	if mt.TradeBase != "AAPLX" {
		t.Errorf("mt.TradeBase=%q, want AAPLX", mt.TradeBase)
	}

	var my MyTrade
	if err := common.JSONUnmarshal([]byte(`{
		"id": "2",
		"currency_pair": "AAPL_USD",
		"trade_base": "AAPLX",
		"trade_quote": "USDC"
	}`), &my); err != nil {
		t.Fatal(err)
	}
	if my.TradeBase != "AAPLX" {
		t.Errorf("my.TradeBase=%q, want AAPLX", my.TradeBase)
	}

	c := NewSpotClient()
	createSvc := c.NewCreateOrderService("AAPL_USD", SideBuy, decimal.RequireFromString("1")).
		SetTradeBase("AAPLX").
		SetTradeQuote("USDC")
	if createSvc.body["trade_base"] != "AAPLX" {
		t.Errorf("createSvc.body[trade_base]=%v, want AAPLX", createSvc.body["trade_base"])
	}

	cancelSvc := c.NewCancelOrdersService().
		SetCurrencyPair("AAPL_USD").
		SetTradeBase("AAPLX").
		SetTradeQuote("USDC")
	if cancelSvc.params["trade_base"] != "AAPLX" {
		t.Errorf("cancelSvc.params[trade_base]=%q, want AAPLX", cancelSvc.params["trade_base"])
	}
}

func TestTokenizedSecurityInfoISIN(t *testing.T) {
	var cur Currency
	if err := common.JSONUnmarshal([]byte(`{
		"currency": "AAPLX",
		"tokenized_security_info": {
			"underlying": "AAPL",
			"current_multiplier": "2",
			"isin": "US0378331005",
			"token_isin": "CH1234567890"
		}
	}`), &cur); err != nil {
		t.Fatal(err)
	}
	info := cur.TokenizedSecurityInfo
	if info.Underlying != "AAPL" || info.CurrentMultiplier != "2" ||
		info.ISIN != "US0378331005" || info.TokenISIN != "CH1234567890" {
		t.Errorf("unexpected tokenized_security_info: %+v", info)
	}
}
