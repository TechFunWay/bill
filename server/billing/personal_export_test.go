package billing

import (
	"testing"
	"time"
)

func TestPersonalExportRecordUsesLocalTimeAndBillReference(t *testing.T) {
	originalLocal := time.Local
	time.Local = time.FixedZone("CST", 8*3600)
	t.Cleanup(func() { time.Local = originalLocal })
	item := PersonalTransaction{
		ID: 123, Kind: KindTransfer, AmountCents: 20000, Category: TransferCategory, Note: "还信用卡",
		OccurredAt: time.Date(2026, 6, 1, 4, 0, 0, 0, time.UTC),
		LedgerName: "日常账本", AccountName: "微信钱包", TargetAccountName: "支付宝钱包",
		Tags: []PersonalTag{{Name: "回导保留标签"}},
	}
	row := personalExportRecord(item)
	if row[0] != "2026-06-01 12:00:00" {
		t.Fatalf("exported time = %q, want local 12:00:00 (item was 04:00 UTC)", row[0])
	}
	if row[2] != "微信钱包 → 支付宝钱包" || row[3] != "转账" || row[4] != TransferCategory {
		t.Fatalf("transfer export columns = %#v", row)
	}
	if row[8] != personalBillReference(123) || row[8] != "B-123" {
		t.Fatalf("bill reference = %q, want B-123", row[8])
	}
	if id, ok := parsePersonalBillReference(row[8]); !ok || id != 123 {
		t.Fatalf("bill reference round trip = %d, %v", id, ok)
	}
}
