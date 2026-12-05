package billing

import (
	"path/filepath"
	"testing"
	"time"

	"smallgo/server/database"

	"gorm.io/gorm"
)

func newBillingTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := database.InitDB(filepath.Join(t.TempDir(), "billing-card-transfer.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { database.CloseDB(db) })
	if err := database.AutoMigrate(db); err != nil {
		t.Fatal(err)
	}
	return db
}

func TestNormalizeCardDay(t *testing.T) {
	day := 20
	if got, err := normalizeCardDay(&day, "账单日"); err != nil || got != 20 {
		t.Fatalf("normalizeCardDay(20) = %d, %v", got, err)
	}
	zero := 0
	if got, err := normalizeCardDay(&zero, "账单日"); err != nil || got != 0 {
		t.Fatalf("normalizeCardDay(0) = %d, %v", got, err)
	}
	if got, err := normalizeCardDay(nil, "账单日"); err != nil || got != 0 {
		t.Fatalf("normalizeCardDay(nil) = %d, %v", got, err)
	}
	for _, invalid := range []int{-1, 32, 99} {
		value := invalid
		if _, err := normalizeCardDay(&value, "还款日"); err == nil {
			t.Fatalf("normalizeCardDay(%d) should fail", invalid)
		}
	}
}

func TestApplyCardDaysOnlyForCreditCards(t *testing.T) {
	billing, due := 5, 23
	credit := PersonalAccount{Type: AccountTypeBankCard, CardKind: CardKindCredit}
	if err := applyCardDays(&credit, personalAccountRequest{BillingDay: &billing, DueDay: &due}); err != nil {
		t.Fatal(err)
	}
	if credit.BillingDay != 5 || credit.DueDay != 23 {
		t.Fatalf("credit card days = %d/%d, want 5/23", credit.BillingDay, credit.DueDay)
	}
	// 储蓄卡即使传了日期也要清空，避免留下过期提醒。
	debit := PersonalAccount{Type: AccountTypeBankCard, CardKind: CardKindDebit}
	if err := applyCardDays(&debit, personalAccountRequest{BillingDay: &billing, DueDay: &due}); err != nil {
		t.Fatal(err)
	}
	if debit.BillingDay != 0 || debit.DueDay != 0 {
		t.Fatalf("debit card kept days: %d/%d", debit.BillingDay, debit.DueDay)
	}
}

func TestValidatePersonalRequestTransfer(t *testing.T) {
	base := personalRequest{Kind: KindTransfer, AmountCents: 5000, AccountID: 1, TargetAccountID: 2, OccurredAt: "2026-12-04"}
	item, err := validatePersonalRequest(base)
	if err != nil {
		t.Fatal(err)
	}
	if item.Category != TransferCategory {
		t.Fatalf("transfer category = %q, want %q", item.Category, TransferCategory)
	}
	if item.TargetAccountID != 2 {
		t.Fatalf("transfer target = %d, want 2", item.TargetAccountID)
	}

	sameAccount := base
	sameAccount.TargetAccountID = 1
	if _, err := validatePersonalRequest(sameAccount); err == nil {
		t.Fatal("transfer to the same account must fail")
	}
	missingTarget := base
	missingTarget.TargetAccountID = 0
	if _, err := validatePersonalRequest(missingTarget); err == nil {
		t.Fatal("transfer without a target must fail")
	}
	// 收支账单不能带转入账户，否则语义会变得含糊。
	expense := personalRequest{Kind: KindExpense, AmountCents: 5000, AccountID: 1, TargetAccountID: 2, Category: "餐饮"}
	if _, err := validatePersonalRequest(expense); err == nil {
		t.Fatal("expense with a target account must fail")
	}
}

func TestLoadPersonalAccountBalancesIncludesTransfers(t *testing.T) {
	db := newBillingTestDB(t)
	user := database.User{Username: "transfer-owner", Password: "test"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	debit := PersonalAccount{UserID: user.ID, Type: AccountTypeBankCard, Name: "储蓄卡", Institution: "招商银行", CardKind: CardKindDebit, OpeningBalanceCents: 100000}
	credit := PersonalAccount{UserID: user.ID, Type: AccountTypeBankCard, Name: "信用卡", Institution: "中国银行", CardKind: CardKindCredit, OpeningBalanceCents: -30000}
	for _, account := range []*PersonalAccount{&debit, &credit} {
		if err := db.Create(account).Error; err != nil {
			t.Fatal(err)
		}
	}
	items := []PersonalTransaction{
		// 信用卡消费：欠款增加。
		{UserID: user.ID, AccountID: credit.ID, Kind: KindExpense, AmountCents: 20000, Category: "餐饮", OccurredAt: time.Now()},
		// 用储蓄卡还信用卡：储蓄卡减少，信用卡增加。
		{UserID: user.ID, AccountID: debit.ID, TargetAccountID: credit.ID, Kind: KindTransfer, AmountCents: 20000, Category: TransferCategory, OccurredAt: time.Now()},
	}
	for i := range items {
		if err := db.Create(&items[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	accounts := []PersonalAccount{debit, credit}
	if err := loadPersonalAccountBalances(db, user.ID, accounts); err != nil {
		t.Fatal(err)
	}
	if accounts[0].BalanceCents != 80000 {
		t.Fatalf("debit balance = %d, want 80000", accounts[0].BalanceCents)
	}
	if accounts[1].BalanceCents != -30000 {
		t.Fatalf("credit balance = %d, want -30000 (opening -30000 -20000 +20000)", accounts[1].BalanceCents)
	}
	var sum int64
	for _, account := range accounts {
		sum += account.BalanceCents
	}
	if sum != 50000 {
		t.Fatalf("transfer changed the account total: %d, want 50000", sum)
	}
}

func TestNextDueOnOrAfter(t *testing.T) {
	today := time.Date(2026, 12, 4, 0, 0, 0, 0, time.Local)
	if got := nextDueOnOrAfter(today, 23).Format("2006-01-02"); got != "2026-12-23" {
		t.Fatalf("due = %s, want 2026-12-23", got)
	}
	// 还款日已过，顺延到下一期。
	if got := nextDueOnOrAfter(time.Date(2026, 12, 25, 0, 0, 0, 0, time.Local), 23).Format("2006-01-02"); got != "2027-01-23" {
		t.Fatalf("next due = %s, want 2027-01-23", got)
	}
	// 今天正好是还款日，按今天算（还有 0 天）。
	if got := nextDueOnOrAfter(time.Date(2026, 12, 23, 0, 0, 0, 0, time.Local), 23).Format("2006-01-02"); got != "2026-12-23" {
		t.Fatalf("today due = %s, want 2026-12-23", got)
	}
	// 2 月没有 31 日时按当月最后一天算。
	if got := nextDueOnOrAfter(time.Date(2027, 2, 1, 0, 0, 0, 0, time.Local), 31).Format("2006-01-02"); got != "2027-02-28" {
		t.Fatalf("clamped due = %s, want 2027-02-28", got)
	}
}

func TestStatementWindowForDue(t *testing.T) {
	// 当月出账、当月还款（5 日出账、23 日还款）：12 月账单覆盖 11/5-12/5。
	start, end := statementWindowForDue(time.Date(2026, 12, 23, 0, 0, 0, 0, time.Local), 5, 23)
	if start.Format("2006-01-02") != "2026-11-05" || end.Format("2006-01-02") != "2026-12-05" {
		t.Fatalf("window = %s..%s, want 2026-11-05..2026-12-05", start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
	// 当月出账、下月还款（20 日出账、次月 8 日还款）：1/8 还款对应 12/20 出的账。
	start, end = statementWindowForDue(time.Date(2027, 1, 8, 0, 0, 0, 0, time.Local), 20, 8)
	if start.Format("2006-01-02") != "2026-11-20" || end.Format("2006-01-02") != "2026-12-20" {
		t.Fatalf("cross-month window = %s..%s, want 2026-11-20..2026-12-20", start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
	// 没有账单日时按上一还款日之后粗略估算。
	start, end = statementWindowForDue(time.Date(2026, 12, 20, 0, 0, 0, 0, time.Local), 0, 20)
	if start.Format("2006-01-02") != "2026-11-20" || end.Format("2006-01-02") != "2026-12-20" {
		t.Fatalf("due-only window = %s..%s", start.Format("2006-01-02"), end.Format("2006-01-02"))
	}
}

func TestStatementNetExpenseCountsRepayment(t *testing.T) {
	db := newBillingTestDB(t)
	user := database.User{Username: "statement-owner", Password: "test"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	credit := PersonalAccount{UserID: user.ID, Type: AccountTypeBankCard, Name: "信用卡", Institution: "中国银行", CardKind: CardKindCredit}
	debit := PersonalAccount{UserID: user.ID, Type: AccountTypeBankCard, Name: "储蓄卡", Institution: "招商银行", CardKind: CardKindDebit}
	for _, account := range []*PersonalAccount{&credit, &debit} {
		if err := db.Create(account).Error; err != nil {
			t.Fatal(err)
		}
	}
	start := time.Date(2026, 11, 24, 0, 0, 0, 0, time.Local)
	end := time.Date(2026, 12, 23, 0, 0, 0, 0, time.Local)
	inside := time.Date(2026, 12, 1, 12, 0, 0, 0, time.Local)
	outside := time.Date(2026, 11, 1, 12, 0, 0, 0, time.Local)
	rows := []PersonalTransaction{
		{UserID: user.ID, AccountID: credit.ID, Kind: KindExpense, AmountCents: 30000, Category: "餐饮", OccurredAt: inside},
		{UserID: user.ID, AccountID: credit.ID, Kind: KindIncome, AmountCents: 5000, Category: "退款", OccurredAt: inside},
		{UserID: user.ID, AccountID: debit.ID, TargetAccountID: credit.ID, Kind: KindTransfer, AmountCents: 10000, Category: TransferCategory, OccurredAt: inside},
		// 从信用卡转出等于取现，本期欠款要加上。
		{UserID: user.ID, AccountID: credit.ID, TargetAccountID: debit.ID, Kind: KindTransfer, AmountCents: 2000, Category: TransferCategory, OccurredAt: inside},
		{UserID: user.ID, AccountID: credit.ID, Kind: KindExpense, AmountCents: 99900, Category: "餐饮", OccurredAt: outside},
	}
	for i := range rows {
		if err := db.Create(&rows[i]).Error; err != nil {
			t.Fatal(err)
		}
	}
	net, err := statementNetExpense(db, user.ID, credit.ID, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if net != 17000 {
		t.Fatalf("statement net = %d, want 17000 (30000 - 5000 - 10000 + 2000)", net)
	}
}

// 账单日当天的消费必须算进本期账单：区间末端要取到当天 23:59:59，
// 否则账单日当天记的账会两头都不算，提醒金额永远是 0（2026-12-05 本机实测踩到）。
func TestStatementWindowIncludesBillDaySpending(t *testing.T) {
	db := newBillingTestDB(t)
	user := database.User{Username: "bill-day-owner", Password: "test"}
	if err := db.Create(&user).Error; err != nil {
		t.Fatal(err)
	}
	credit := PersonalAccount{UserID: user.ID, Type: AccountTypeBankCard, Name: "信用卡", Institution: "中国银行", CardKind: CardKindCredit, BillingDay: 5, DueDay: 23}
	if err := db.Create(&credit).Error; err != nil {
		t.Fatal(err)
	}
	billDay := time.Date(2026, 12, 5, 15, 15, 0, 0, time.Local)
	if err := db.Create(&PersonalTransaction{
		UserID: user.ID, AccountID: credit.ID, Kind: KindExpense, AmountCents: 30000, Category: "餐饮", OccurredAt: billDay,
	}).Error; err != nil {
		t.Fatal(err)
	}
	due := nextDueOnOrAfter(time.Date(2026, 12, 5, 0, 0, 0, 0, time.Local), credit.DueDay)
	start, end := statementWindowForDue(due, credit.BillingDay, credit.DueDay)
	net, err := statementNetExpense(db, user.ID, credit.ID, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if net != 30000 {
		t.Fatalf("bill-day statement net = %d, want 30000", net)
	}
}
