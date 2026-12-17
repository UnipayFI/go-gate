package crossex

import (
	"testing"

	"github.com/UnipayFI/go-gate/v4/common"
	"github.com/UnipayFI/go-gate/v4/internal/testutil"
	"github.com/shopspring/decimal"
)

func TestCrossexV4106186Decode(t *testing.T) {
	var coin CrossexTransferCoin
	if err := common.JSONUnmarshal([]byte(`{"coin":"USDT","min_trans_amount":"10.5","est_fee":"0.25","precision":6,"is_disabled":0}`), &coin); err != nil {
		t.Fatal(err)
	}
	if !coin.MinTransAmount.Equal(decimal.RequireFromString("10.5")) || !coin.EstFee.Equal(decimal.RequireFromString("0.25")) {
		t.Errorf("transfer coin: min_trans_amount=%s est_fee=%s", coin.MinTransAmount, coin.EstFee)
	}

	var tr CrossexTrade
	if err := common.JSONUnmarshal([]byte(`{"order_id":"1","symbol":"US_STOCK_AAPL_USDT","qty":"2","price":"200","fx_rate":"1.0005","create_time":"1700000000000"}`), &tr); err != nil {
		t.Fatal(err)
	}
	if !tr.FXRate.Equal(decimal.RequireFromString("1.0005")) {
		t.Errorf("trade: fx_rate=%s", tr.FXRate)
	}

	var pos CrossexPosition
	if err := common.JSONUnmarshal([]byte(`{"symbol":"BINANCE_FUTURE_BTC_USDT","isolated_margin":"0","margin_mode":"CROSS","liq_price":"0","risk_limits":[{"symbol":"BINANCE_FUTURE_BTC_USDT","tiers":[{"min_risk_limit_value":"0","max_risk_limit_value":"50000","quick_cal_amount":"0","leverage_max":"50","maintenance_rate":"0.005","tier":"1"}]}]}`), &pos); err != nil {
		t.Fatal(err)
	}
	if len(pos.RiskLimits) != 1 || len(pos.RiskLimits[0].Tiers) != 1 || pos.RiskLimits[0].Tiers[0].Tier != "1" {
		t.Errorf("position risk_limits: %+v", pos.RiskLimits)
	}

	var acct CrossexAccount
	if err := common.JSONUnmarshal([]byte(`{"user_id":"1","assets":[{"coin":"BTC","price":"95000.5","balance":"1"}]}`), &acct); err != nil {
		t.Fatal(err)
	}
	if len(acct.Assets) != 1 || !acct.Assets[0].Price.Equal(decimal.RequireFromString("95000.5")) {
		t.Errorf("account asset price: %+v", acct.Assets)
	}
}

func TestCrossexV4106194Decode(t *testing.T) {
	t.Run("PredictionSymbol", func(t *testing.T) {
		raw := []byte(`[{
			"symbol":"POLYMARKET_123456","exchange_type":"POLYMARKET","market_id":"123456",
			"title":"Bitcoin price prediction","question":"Will Bitcoin exceed $100,000 before the specified date?",
			"slug":"btc-above-100000","yes_outcome":"Yes","no_outcome":"No",
			"yes_asset_id":"12345678901","no_asset_id":"12345678902","state":"live",
			"min_size":"5","min_notional":"1","lot_size":"0.01","tick_size":"0.01",
			"taker_rate":"0.03","maker_rate":"0","fee_type":"crypto",
			"start_time":1796083200000,"end_time":1798761600000
		}]`)
		var got []CrossexPredictionSymbol
		if err := common.JSONUnmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].Symbol != "POLYMARKET_123456" || got[0].StartTime.UnixMilli() != 1796083200000 || got[0].EndTime.UnixMilli() != 1798761600000 {
			t.Fatalf("unexpected prediction symbol: %+v", got)
		}
		testutil.AssertCovers(t, "crossex/prediction/rule/symbols", raw, got)
	})

	t.Run("FundAccount", func(t *testing.T) {
		raw := []byte(`{
			"user_id":10001,
			"assets":[{"user_id":10001,"coin":"USDC","available_balance":"94.8","balance":"94.8"}],
			"create_time":1797292800000,"update_time":1797292801000
		}`)
		var got CrossexFundAccount
		if err := common.JSONUnmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got.UserID != 10001 || len(got.Assets) != 1 || !got.Assets[0].Balance.Equal(decimal.RequireFromString("94.8")) || got.CreateTime.UnixMilli() != 1797292800000 {
			t.Fatalf("unexpected fund account: %+v", got)
		}
		testutil.AssertCovers(t, "crossex/fund_accounts", raw, got)
	})

	t.Run("FundAccountBook", func(t *testing.T) {
		raw := []byte(`[{
			"user_id":10001,"id":"456789012","business_id":"345678901","coin":"USDC",
			"symbol":"POLYMARKET_123456","statement_type":"TRANSACTION","exchange_type":"POLYMARKET",
			"balance":"94.8","change":"-5.2","create_time":1797292800000
		}]`)
		var got []CrossexFundAccountBookRecord
		if err := common.JSONUnmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ID != "456789012" || !got[0].Change.Equal(decimal.RequireFromString("-5.2")) || got[0].CreateTime.UnixMilli() != 1797292800000 {
			t.Fatalf("unexpected fund account book: %+v", got)
		}
		testutil.AssertCovers(t, "crossex/fund_account_book", raw, got)
	})

	t.Run("PredictionOrder", func(t *testing.T) {
		raw := []byte(`{
			"user_id":10001,"order_id":123456789,"text":"prediction-001",
			"symbol":"POLYMARKET_123456","outcome":"YES","side":"BUY","type":"LIMIT",
			"attribute":"COMMON","qty":"10","quote_qty":"0","price":"0.52",
			"executed_qty":"10","executed_avg_price":"0.52","executed_amount":"5.2",
			"time_in_force":"GTC","state":"FILLED","reason":"",
			"last_executed_qty":"10","last_executed_price":"0.52","last_executed_amount":"5.2",
			"fee":"0","fee_coin":"USDC","create_time":1797292800000,"update_time":1797292801000
		}`)
		var got CrossexPredictionOrder
		if err := common.JSONUnmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got.OrderID != 123456789 || got.Outcome != "YES" || !got.Price.Equal(decimal.RequireFromString("0.52")) || got.UpdateTime.UnixMilli() != 1797292801000 {
			t.Fatalf("unexpected prediction order: %+v", got)
		}
		testutil.AssertCovers(t, "crossex/prediction/orders", raw, got)
	})

	t.Run("PredictionTrade", func(t *testing.T) {
		raw := []byte(`[{
			"user_id":10001,"transaction_id":345678901,"order_id":123456789,"text":"prediction-001",
			"exchange_type":"POLYMARKET","symbol":"POLYMARKET_123456","outcome":"YES","side":"BUY",
			"qty":"10","price":"0.52","fee_coin":"USDC","fee":"0","fee_rate":"0",
			"match_role":"MAKER","rpnl":"0","create_time":1797292800000
		}]`)
		var got []CrossexPredictionTrade
		if err := common.JSONUnmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].TransactionID != 345678901 || got[0].MatchRole != "MAKER" || got[0].CreateTime.UnixMilli() != 1797292800000 {
			t.Fatalf("unexpected prediction trade: %+v", got)
		}
		testutil.AssertCovers(t, "crossex/prediction/history_trades", raw, got)
	})

	t.Run("PredictionPosition", func(t *testing.T) {
		raw := []byte(`[{
			"position_id":234567890,"user_id":10001,"symbol":"POLYMARKET_123456","outcome":"YES",
			"asset_id":"12345678901","position_qty":"10","position_value":"5.2",
			"upnl":"0","upnl_rate":"0","entry_price":"0.52","last_price":"0.52","fee":"0",
			"closed_pnl":"0","closed_pnl_rate":"0","closed_avg_price":"0",
			"max_position_qty":"10","closed_qty":"0","closed_value":"0",
			"create_time":1797292800000,"update_time":1797292801000
		}]`)
		var got []CrossexPredictionPosition
		if err := common.JSONUnmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].PositionID != 234567890 || !got[0].PositionValue.Equal(decimal.RequireFromString("5.2")) {
			t.Fatalf("unexpected prediction position: %+v", got)
		}
		testutil.AssertCovers(t, "crossex/prediction/positions", raw, got)
	})

	t.Run("PredictionHistoricalPosition", func(t *testing.T) {
		raw := []byte(`[{
			"user_id":10001,"position_id":234567890,"symbol":"POLYMARKET_123456","outcome":"YES",
			"closed_type":"COMPLETE_CLOSED","closed_pnl":"0","closed_pnl_rate":"0",
			"open_avg_price":"0.52","closed_avg_price":"0.52","max_position_qty":"10",
			"closed_qty":"10","fee":"0","create_time":1797292800000,"update_time":1797292801000,
			"closed_value":"5.2"
		}]`)
		var got []CrossexPredictionHistoricalPosition
		if err := common.JSONUnmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ClosedType != "COMPLETE_CLOSED" || !got[0].ClosedValue.Equal(decimal.RequireFromString("5.2")) {
			t.Fatalf("unexpected prediction historical position: %+v", got)
		}
		testutil.AssertCovers(t, "crossex/prediction/history_positions", raw, got)
	})
}
