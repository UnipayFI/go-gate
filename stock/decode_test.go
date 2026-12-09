package stock

import (
	"testing"

	"github.com/UnipayFI/go-gate/v4/common"
)

func TestStockSymbolISIN(t *testing.T) {
	var listResp StockSymbolsResponse
	if err := common.JSONUnmarshal([]byte(`{
		"label": "",
		"timestamp": 1700000000000,
		"data": {
			"total": 1,
			"total_page": 1,
			"list": [{"symbol": "AAPL", "exchange": "us", "isin": "US0378331005"}]
		}
	}`), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Data.List) != 1 || listResp.Data.List[0].ISIN != "US0378331005" {
		t.Errorf("symbols list=%+v", listResp.Data.List)
	}

	var detailResp StockSymbolDetailsResponse
	if err := common.JSONUnmarshal([]byte(`{
		"label": "",
		"timestamp": 1700000000000,
		"data": {
			"total": 1,
			"total_page": 1,
			"list": [{"symbol": "AAPL", "exchange": "us", "isin": "US0378331005"}]
		}
	}`), &detailResp); err != nil {
		t.Fatal(err)
	}
	if len(detailResp.Data.List) != 1 || detailResp.Data.List[0].ISIN != "US0378331005" {
		t.Errorf("symbol details list=%+v", detailResp.Data.List)
	}
}
