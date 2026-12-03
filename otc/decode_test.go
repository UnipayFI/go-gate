package otc

import (
	"testing"

	"github.com/UnipayFI/go-gate/v4/common"
	"github.com/shopspring/decimal"
)

func TestStableCoinOrderDetailDecode(t *testing.T) {
	const fullPayload = `{
		"code": 0,
		"message": "success",
		"data": {
			"id": 1,
			"uid": 123456,
			"trade_no": "20261202000000000001",
			"source": "global",
			"pay_coin": "USDT",
			"get_coin": "USDC",
			"pay_amount": "100000000000",
			"get_amount": "99900000000",
			"actual_get_amount": "99900000000",
			"rate": "100100100",
			"status": "DONE",
			"transfer_status": "DONE",
			"client_order_id": "example-convert-order-1",
			"paid_time": "2026-12-02 08:00:01",
			"create_time": "2026-12-02 08:00:00",
			"update_time": "2026-12-02 08:00:02",
			"order_type": "1",
			"order_type_text": "Online"
		},
		"timestamp": 1796198402
	}`
	var resp OTCStableCoinOrderDetailResponse
	if err := common.JSONUnmarshal([]byte(fullPayload), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Code != 0 || resp.Message != "success" || resp.Timestamp != 1796198402 {
		t.Errorf("envelope=%+v", resp)
	}
	d := resp.Data
	if d.ID != 1 || d.UID != 123456 || d.TradeNo != "20261202000000000001" || d.Source != "global" {
		t.Errorf("ids=%+v", d)
	}
	if d.PayCoin != "USDT" || d.GetCoin != "USDC" {
		t.Errorf("coins=%s/%s", d.PayCoin, d.GetCoin)
	}
	if !d.PayAmount.Equal(decimal.RequireFromString("100000000000")) ||
		!d.GetAmount.Equal(decimal.RequireFromString("99900000000")) ||
		!d.ActualGetAmount.Equal(decimal.RequireFromString("99900000000")) ||
		!d.Rate.Equal(decimal.RequireFromString("100100100")) {
		t.Errorf("amounts=%s/%s/%s rate=%s", d.PayAmount, d.GetAmount, d.ActualGetAmount, d.Rate)
	}
	if d.Status != "DONE" || d.TransferStatus != "DONE" || d.ClientOrderID != "example-convert-order-1" ||
		d.PaidTime != "2026-12-02 08:00:01" || d.CreateTime != "2026-12-02 08:00:00" ||
		d.UpdateTime != "2026-12-02 08:00:02" || d.OrderType != "1" || d.OrderTypeText != "Online" {
		t.Errorf("metadata=%+v", d)
	}

	const nullablePayload = `{
		"code": 0,
		"message": "success",
		"data": {
			"id": 2,
			"trade_no": "20261202000000000002",
			"pay_coin": "USDT",
			"get_coin": "USDC",
			"pay_amount": "50000000000",
			"get_amount": "49950000000",
			"actual_get_amount": null,
			"rate": "100100100",
			"status": "PROCESSING",
			"transfer_status": null,
			"client_order_id": null,
			"paid_time": null,
			"create_time": "2026-12-02 09:00:00",
			"update_time": null,
			"order_type": "1",
			"order_type_text": "Online"
		},
		"timestamp": 1796202000
	}`
	var nullResp OTCStableCoinOrderDetailResponse
	if err := common.JSONUnmarshal([]byte(nullablePayload), &nullResp); err != nil {
		t.Fatal(err)
	}
	nd := nullResp.Data
	if nd.ID != 2 || !nd.ActualGetAmount.IsZero() || nd.TransferStatus != "" || nd.ClientOrderID != "" || nd.PaidTime != "" || nd.UpdateTime != "" {
		t.Errorf("nullable decode=%+v", nd)
	}
}
