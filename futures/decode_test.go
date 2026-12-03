package futures

import (
	"testing"
	"time"

	"github.com/UnipayFI/go-gate/v4/common"
)

// TestMicrosecondFields decodes the v4.106.181 docs samples offline: live
// payloads did not carry the *_us keys yet when they were added.
func TestMicrosecondFields(t *testing.T) {
	var ob FuturesOrderBook
	if err := common.JSONUnmarshal([]byte(`{"id":123456,"current":1623898993.123456,"current_us":1623898993123456,
		"update":1623898993.121456,"update_us":1623898993121456,"asks":[],"bids":[]}`), &ob); err != nil {
		t.Fatal(err)
	}
	if !ob.CurrentUs.Equal(time.UnixMicro(1623898993123456)) || !ob.UpdateUs.Equal(time.UnixMicro(1623898993121456)) {
		t.Errorf("order book: current_us=%s update_us=%s", ob.CurrentUs, ob.UpdateUs)
	}
	if ob.CurrentUs.Year() != 2021 {
		t.Errorf("order book: current_us decoded to %s, want 2021", ob.CurrentUs)
	}

	var o FuturesOrder
	if err := common.JSONUnmarshal([]byte(`{"id":1,"create_time":1546569968.123456,"create_time_us":1546569968123456,
		"update_time":1546569970.456789,"update_time_us":1546569970456789}`), &o); err != nil {
		t.Fatal(err)
	}
	if !o.CreateTimeUs.Equal(time.UnixMicro(1546569968123456)) || !o.UpdateTimeUs.Equal(time.UnixMicro(1546569970456789)) {
		t.Errorf("order: create_time_us=%s update_time_us=%s", o.CreateTimeUs, o.UpdateTimeUs)
	}
	if !o.FinishTimeUs.IsZero() {
		t.Errorf("order: omitted finish_time_us decoded to %s, want zero", o.FinishTimeUs)
	}

	var tr FuturesTrade
	if err := common.JSONUnmarshal([]byte(`{"id":10,"create_time":1623898993,"create_time_ms":1623898993.123,"create_time_us":1623898993123456,"contract":"BTC_USDT","size":1,"price":"40000"}`), &tr); err != nil {
		t.Fatal(err)
	}
	if !tr.CreateTimeUs.Equal(time.UnixMicro(1623898993123456)) {
		t.Errorf("trade: create_time_us=%s", tr.CreateTimeUs)
	}

	var mt FuturesMyTrade
	if err := common.JSONUnmarshal([]byte(`{"id":11,"create_time":1623898993.123,"create_time_us":1623898993123456,"contract":"BTC_USDT","order_id":"1","size":1,"price":"40000"}`), &mt); err != nil {
		t.Fatal(err)
	}
	if !mt.CreateTimeUs.Equal(time.UnixMicro(1623898993123456)) {
		t.Errorf("my_trade: create_time_us=%s", mt.CreateTimeUs)
	}
}

func TestCancelBatchResultDecode(t *testing.T) {
	var res []FuturesCancelBatchResult
	if err := common.JSONUnmarshal([]byte(`[
		{"user_id":111,"id":"123456","contract":"BTC_USDT","succeeded":true,"message":""},
		{"user_id":111,"id":"123457","succeeded":false,"message":"ORDER_NOT_FOUND"}
	]`), &res); err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 {
		t.Fatalf("len=%d, want 2", len(res))
	}
	if !res[0].Succeeded || res[0].Contract != "BTC_USDT" {
		t.Errorf("res[0]=%+v, want succeeded=true contract=BTC_USDT", res[0])
	}
	if res[1].Succeeded || res[1].Contract != "" {
		t.Errorf("res[1]=%+v, want succeeded=false contract=\"\"", res[1])
	}
}
