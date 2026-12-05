package billing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"smallgo/server/audit"
	"smallgo/server/response"
	"smallgo/server/sysconfig"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type personalBankOption struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Short string `json:"short"`
	Color string `json:"color"`
}

var personalBankOptions = []personalBankOption{
	{Code: "ICBC", Name: "中国工商银行", Short: "工", Color: "#C81920"},
	{Code: "ABC", Name: "中国农业银行", Short: "农", Color: "#008B78"},
	{Code: "BOC", Name: "中国银行", Short: "中", Color: "#A71930"},
	{Code: "CCB", Name: "中国建设银行", Short: "建", Color: "#0B56A7"},
	{Code: "BOCOM", Name: "交通银行", Short: "交", Color: "#163F8F"},
	{Code: "PSBC", Name: "中国邮政储蓄银行", Short: "邮", Color: "#16815D"},
	{Code: "CMB", Name: "招商银行", Short: "招", Color: "#C9162E"},
	{Code: "CITIC", Name: "中信银行", Short: "信", Color: "#D71920"},
	{Code: "CEB", Name: "中国光大银行", Short: "光", Color: "#6B2C91"},
	{Code: "HXB", Name: "华夏银行", Short: "华", Color: "#D71920"},
	{Code: "CMBC", Name: "中国民生银行", Short: "民", Color: "#009B74"},
	{Code: "GDB", Name: "广发银行", Short: "广", Color: "#C71F25"},
	{Code: "PAB", Name: "平安银行", Short: "平", Color: "#F26B21"},
	{Code: "CIB", Name: "兴业银行", Short: "兴", Color: "#0B4C9B"},
	{Code: "SPDB", Name: "浦发银行", Short: "浦", Color: "#253B80"},
	{Code: "CZB", Name: "浙商银行", Short: "浙", Color: "#D51C2F"},
	{Code: "EGBANK", Name: "恒丰银行", Short: "恒", Color: "#C51826"},
	{Code: "CBHB", Name: "渤海银行", Short: "渤", Color: "#2456A6"},
	{Code: "BOB", Name: "北京银行", Short: "京", Color: "#D71920"},
	{Code: "BOS", Name: "上海银行", Short: "上", Color: "#263B80"},
	{Code: "JSB", Name: "江苏银行", Short: "苏", Color: "#1C5AA5"},
	{Code: "BOHAIB", Name: "天津银行", Short: "津", Color: "#145CA8"},
	{Code: "HEBB", Name: "河北银行", Short: "冀", Color: "#0066A4"},
	{Code: "CBB", Name: "沧州银行", Short: "沧", Color: "#0068B7"},
	{Code: "BOCD", Name: "承德银行", Short: "承", Color: "#B01F2E"},
	{Code: "SJZB", Name: "石家庄银行", Short: "石", Color: "#0B659E"},
	{Code: "JINCHB", Name: "晋城银行", Short: "晋", Color: "#C51D2A"},
	{Code: "JZCB", Name: "晋中银行", Short: "晋中", Color: "#B51E2B"},
	{Code: "BOIMC", Name: "内蒙古银行", Short: "蒙", Color: "#007F62"},
	{Code: "BOD", Name: "大连银行", Short: "连", Color: "#0068B7"},
	{Code: "SHENGJING", Name: "盛京银行", Short: "盛", Color: "#D71920"},
	{Code: "JLBANK", Name: "吉林银行", Short: "吉", Color: "#E1272D"},
	{Code: "HRBB", Name: "哈尔滨银行", Short: "哈", Color: "#0B5FAA"},
	{Code: "NBCB", Name: "宁波银行", Short: "宁", Color: "#E2232A"},
	{Code: "HZCB", Name: "杭州银行", Short: "杭", Color: "#0068B7"},
	{Code: "WZCB", Name: "温州银行", Short: "温", Color: "#D71920"},
	{Code: "TAILONG", Name: "浙江泰隆商业银行", Short: "泰", Color: "#E2232A"},
	{Code: "MINTAI", Name: "浙江民泰商业银行", Short: "民泰", Color: "#14805E"},
	{Code: "CZCB", Name: "浙江稠州商业银行", Short: "稠", Color: "#C7192A"},
	{Code: "HFB", Name: "徽商银行", Short: "徽", Color: "#B01F2E"},
	{Code: "FJHX", Name: "福建海峡银行", Short: "海", Color: "#006D5B"},
	{Code: "XMB", Name: "厦门银行", Short: "厦", Color: "#1B4E96"},
	{Code: "JXB", Name: "江西银行", Short: "赣", Color: "#D71920"},
	{Code: "JNB", Name: "济宁银行", Short: "济", Color: "#1A5AA6"},
	{Code: "QDB", Name: "青岛银行", Short: "青", Color: "#D71920"},
	{Code: "QLB", Name: "齐鲁银行", Short: "齐", Color: "#0068B7"},
	{Code: "ZZB", Name: "郑州银行", Short: "郑", Color: "#C7192A"},
	{Code: "ZMDB", Name: "中原银行", Short: "中原", Color: "#E2232A"},
	{Code: "HBC", Name: "湖北银行", Short: "鄂", Color: "#0068B7"},
	{Code: "HNB", Name: "汉口银行", Short: "汉", Color: "#C7192A"},
	{Code: "CSCB", Name: "长沙银行", Short: "长", Color: "#E2232A"},
	{Code: "GRCB", Name: "广州农村商业银行", Short: "穗农", Color: "#00876A"},
	{Code: "CGB", Name: "广州银行", Short: "穗", Color: "#D71920"},
	{Code: "DGB", Name: "东莞银行", Short: "莞", Color: "#C7192A"},
	{Code: "BGB", Name: "广西北部湾银行", Short: "桂", Color: "#0068B7"},
	{Code: "HKB", Name: "海南银行", Short: "琼", Color: "#007C67"},
	{Code: "CQB", Name: "重庆银行", Short: "渝", Color: "#D71920"},
	{Code: "CQRCB", Name: "重庆农村商业银行", Short: "渝农", Color: "#14805E"},
	{Code: "CDCB", Name: "成都银行", Short: "蓉", Color: "#D71920"},
	{Code: "SCB", Name: "四川银行", Short: "川", Color: "#D71920"},
	{Code: "GYB", Name: "贵阳银行", Short: "筑", Color: "#0068B7"},
	{Code: "GZB", Name: "贵州银行", Short: "黔", Color: "#B01F2E"},
	{Code: "FUDIAN", Name: "富滇银行", Short: "滇", Color: "#A71930"},
	{Code: "XAB", Name: "西安银行", Short: "西", Color: "#D71920"},
	{Code: "LZB", Name: "兰州银行", Short: "兰", Color: "#1A5AA6"},
	{Code: "QHB", Name: "青海银行", Short: "青海", Color: "#007C67"},
	{Code: "NXB", Name: "宁夏银行", Short: "宁夏", Color: "#0068B7"},
	{Code: "URMQB", Name: "乌鲁木齐银行", Short: "乌", Color: "#0068B7"},
	{Code: "SRCB", Name: "上海农商银行", Short: "沪农", Color: "#006A50"},
	{Code: "BJRCB", Name: "北京农商银行", Short: "京农", Color: "#16815D"},
	{Code: "JRCB", Name: "江苏农村商业银行", Short: "苏农", Color: "#14805E"},
	{Code: "MYBANK", Name: "网商银行", Short: "网", Color: "#1677FF"},
	{Code: "WEBANK", Name: "微众银行", Short: "微", Color: "#00A66A"},
	{Code: "XWBank", Name: "新网银行", Short: "新", Color: "#5A45D8"},
	{Code: "Z-BANK", Name: "众邦银行", Short: "众", Color: "#E2232A"},
	{Code: "HSBC", Name: "汇丰银行", Short: "汇", Color: "#DB0011"},
	{Code: "STANDARDCHARTERED", Name: "渣打银行", Short: "渣", Color: "#0072AA"},
	{Code: "HKBEA", Name: "东亚银行", Short: "东", Color: "#D71920"},
	{Code: "CITI", Name: "花旗银行", Short: "花", Color: "#056DAE"},
	{Code: "DBS", Name: "星展银行", Short: "星", Color: "#D71920"},
	{Code: "HANGSENG", Name: "恒生银行", Short: "恒生", Color: "#00856A"},
	{Code: "OCBC", Name: "华侨银行", Short: "侨", Color: "#D71920"},
	{Code: "UOB", Name: "大华银行", Short: "大华", Color: "#193E8C"},
	{Code: "MUFG", Name: "三菱日联银行", Short: "日联", Color: "#D71920"},
	{Code: "SMBC", Name: "三井住友银行", Short: "三井", Color: "#00856A"},
	{Code: "MIZUHO", Name: "瑞穗银行", Short: "瑞穗", Color: "#174A96"},
	{Code: "OTHER", Name: "其他银行", Short: "其他", Color: "#596174"},
}

var personalBankNames = func() map[string]bool {
	result := make(map[string]bool, len(personalBankOptions))
	for _, item := range personalBankOptions {
		result[item.Name] = true
	}
	return result
}()

type personalAccountRequest struct {
	Type        string `json:"type"`
	Name        string `json:"name"`
	Institution string `json:"institution"`
	Identifier  string `json:"identifier"`
	CardKind    string `json:"card_kind"`
	CardNumber  string `json:"card_number"`
	// OpeningBalanceCents 为空指针表示保持原值，仅在更新接口生效。
	OpeningBalanceCents *int64 `json:"opening_balance_cents"`
	// BillingDay / DueDay 只对信用卡有效，为空指针表示保持原值（新建时为 0，即不设置）。
	BillingDay *int `json:"billing_day"`
	DueDay     *int `json:"due_day"`
}

// maxMoneyCents 与个人账单金额上限保持一致，允许负数以表达信用卡欠款等场景。
const maxMoneyCents = 999999999999

// normalizeCardDay 校验账单日 / 还款日：0 表示不设置，否则必须是 1-31。
func normalizeCardDay(value *int, label string) (int, error) {
	if value == nil {
		return 0, nil
	}
	if *value < 0 || *value > 31 {
		return 0, errors.New(label + "请填写 1 至 31 之间的日期")
	}
	return *value, nil
}

func normalizeOpeningBalance(value *int64) (int64, error) {
	if value == nil {
		return 0, nil
	}
	if *value < -maxMoneyCents || *value > maxMoneyCents {
		return 0, errors.New("初始余额数值超出范围")
	}
	return *value, nil
}

// loadPersonalAccountBalances fills BalanceCents for each account as opening
// balance plus income minus expense, using one grouped query for all accounts.
func loadPersonalAccountBalances(db *gorm.DB, userID uint, items []PersonalAccount) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]uint, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	net, err := personalAccountNetChanges(db, userID, ids)
	if err != nil {
		return err
	}
	for i := range items {
		items[i].BalanceCents = items[i].OpeningBalanceCents + net[items[i].ID]
	}
	return nil
}

// personalAccountNetChanges returns how much each account gained (positive) or
// lost (negative) across all of its transactions. Income adds, expense
// subtracts, and a transfer subtracts from the source account while adding to
// the target account, so moving money between accounts never changes the sum.
func personalAccountNetChanges(db *gorm.DB, userID uint, accountIDs []uint) (map[uint]int64, error) {
	net := make(map[uint]int64, len(accountIDs))
	if len(accountIDs) == 0 {
		return net, nil
	}
	var rows []struct {
		AccountID uint
		Kind      string
		Total     int64
	}
	if err := db.Model(&PersonalTransaction{}).
		Select("account_id, kind, COALESCE(SUM(amount_cents), 0) AS total").
		Where("user_id = ? AND account_id IN ?", userID, accountIDs).
		Group("account_id, kind").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		if row.Kind == KindIncome {
			net[row.AccountID] += row.Total
		} else {
			net[row.AccountID] -= row.Total
		}
	}
	var incoming []struct {
		TargetAccountID uint
		Total           int64
	}
	if err := db.Model(&PersonalTransaction{}).
		Select("target_account_id, COALESCE(SUM(amount_cents), 0) AS total").
		Where("user_id = ? AND kind = ? AND target_account_id IN ?", userID, KindTransfer, accountIDs).
		Group("target_account_id").Scan(&incoming).Error; err != nil {
		return nil, err
	}
	for _, row := range incoming {
		net[row.TargetAccountID] += row.Total
	}
	return net, nil
}

func normalizePersonalAccount(req personalAccountRequest) (PersonalAccount, error) {
	account := PersonalAccount{
		Type: strings.TrimSpace(req.Type), Name: cleanText(req.Name, 80),
		Institution: cleanText(req.Institution, 80), Identifier: cleanText(req.Identifier, 64), CardKind: strings.TrimSpace(req.CardKind),
	}
	if account.Name == "" {
		return PersonalAccount{}, errors.New("请输入账户名称")
	}
	switch account.Type {
	case AccountTypeBankCard:
		if !personalBankNames[account.Institution] {
			return PersonalAccount{}, errors.New("请选择有效的银行")
		}
		if account.CardKind != CardKindDebit && account.CardKind != CardKindCredit {
			return PersonalAccount{}, errors.New("请选择储蓄卡或信用卡")
		}
		account.Identifier = ""
	case AccountTypeWechat:
		account.Institution = "微信"
		account.CardKind = ""
	case AccountTypeAlipay:
		account.Institution = "支付宝"
		account.CardKind = ""
	default:
		return PersonalAccount{}, errors.New("请选择有效的账户类型")
	}
	return account, nil
}

// applyCardDays copies the requested statement/repayment days onto the account.
// Only credit cards keep them: debit cards, WeChat and Alipay clear both fields
// so a downgraded card never leaves a stale reminder behind.
func applyCardDays(account *PersonalAccount, req personalAccountRequest) error {
	billingDay, err := normalizeCardDay(req.BillingDay, "账单日")
	if err != nil {
		return err
	}
	dueDay, err := normalizeCardDay(req.DueDay, "还款日")
	if err != nil {
		return err
	}
	if account.Type == AccountTypeBankCard && account.CardKind == CardKindCredit {
		account.BillingDay = billingDay
		account.DueDay = dueDay
		return nil
	}
	account.BillingDay = 0
	account.DueDay = 0
	return nil
}

func normalizeCardNumber(value string) (string, error) {
	value = strings.NewReplacer(" ", "", "-", "").Replace(strings.TrimSpace(value))
	if len(value) < 12 || len(value) > 19 {
		return "", errors.New("请输入 12 至 19 位银行卡号")
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return "", errors.New("银行卡号只能包含数字")
		}
	}
	if !validLuhn(value) {
		return "", errors.New("银行卡号校验失败，请检查后重试")
	}
	return value, nil
}

func validLuhn(value string) bool {
	sum, double := 0, false
	for i := len(value) - 1; i >= 0; i-- {
		digit := int(value[i] - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}
	return sum%10 == 0
}

func cardFingerprint(db *gorm.DB, cardNumber string) (string, error) {
	secret, err := sysconfig.GetConfig(db, "jwt_secret", 0)
	if err != nil || secret == "" {
		return "", errors.New("读取银行卡校验密钥失败")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(cardNumber))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func prepareBankCard(db *gorm.DB, account *PersonalAccount, cardNumber string) error {
	normalized, err := normalizeCardNumber(cardNumber)
	if err != nil {
		return err
	}
	fingerprint, err := cardFingerprint(db, normalized)
	if err != nil {
		return err
	}
	account.Identifier = normalized[len(normalized)-4:]
	account.CardFingerprint = &fingerprint
	return nil
}

func duplicateCard(db *gorm.DB, userID uint, fingerprint string, excludeID uint) (bool, error) {
	query := db.Model(&PersonalAccount{}).Where("user_id = ? AND card_fingerprint = ?", userID, fingerprint)
	if excludeID > 0 {
		query = query.Where("id <> ?", excludeID)
	}
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func personalAccountConflictMessage(err error) string {
	message := strings.ToLower(err.Error())
	if strings.Contains(message, "card_fingerprint") || strings.Contains(message, "idx_personal_account_user_card") {
		return "这张银行卡已经添加过了"
	}
	if strings.Contains(message, "unique") {
		return "账户名称已存在"
	}
	return ""
}

func handlePersonalAccountOptions() gin.HandlerFunc {
	return func(c *gin.Context) {
		response.Success(c, gin.H{"banks": personalBankOptions, "card_kinds": []gin.H{{"value": CardKindDebit, "label": "储蓄卡"}, {"value": CardKindCredit, "label": "信用卡"}}})
	}
}

func ownedPersonalAccount(db *gorm.DB, userID, accountID uint, writable bool) (PersonalAccount, error) {
	if accountID == 0 {
		return PersonalAccount{}, errors.New("账户不存在")
	}
	query := db.Where("id = ? AND user_id = ?", accountID, userID)
	if writable {
		query = query.Where("archived = ?", false)
	}
	var account PersonalAccount
	if err := query.First(&account).Error; err != nil {
		return PersonalAccount{}, err
	}
	return account, nil
}

func handleListPersonalAccounts(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		query := db.Where("user_id = ?", c.GetUint("userID"))
		if c.Query("include_archived") != "true" {
			query = query.Where("archived = ?", false)
		}
		var items []PersonalAccount
		if err := query.Order("archived ASC, updated_at DESC, id DESC").Find(&items).Error; err != nil {
			response.ErrorInternal(c, "获取账户失败")
			return
		}
		for i := range items {
			if err := db.Model(&PersonalTransaction{}).Where("user_id = ? AND account_id = ?", c.GetUint("userID"), items[i].ID).Count(&items[i].TransactionCount).Error; err != nil {
				response.ErrorInternal(c, "获取账户失败")
				return
			}
		}
		if err := loadPersonalAccountBalances(db, c.GetUint("userID"), items); err != nil {
			response.ErrorInternal(c, "获取账户失败")
			return
		}
		response.Success(c, items)
	}
}

func handleCreatePersonalAccount(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req personalAccountRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "请输入完整账户信息")
			return
		}
		account, err := normalizePersonalAccount(req)
		if err != nil {
			response.ErrorBadRequest(c, err.Error())
			return
		}
		openingBalance, err := normalizeOpeningBalance(req.OpeningBalanceCents)
		if err != nil {
			response.ErrorBadRequest(c, err.Error())
			return
		}
		account.OpeningBalanceCents = openingBalance
		if err := applyCardDays(&account, req); err != nil {
			response.ErrorBadRequest(c, err.Error())
			return
		}
		account.UserID = c.GetUint("userID")
		if account.Type == AccountTypeBankCard {
			if strings.TrimSpace(req.CardNumber) != "" {
				if err := prepareBankCard(db, &account, req.CardNumber); err != nil {
					response.ErrorBadRequest(c, err.Error())
					return
				}
				duplicate, err := duplicateCard(db, account.UserID, *account.CardFingerprint, 0)
				if err != nil {
					response.ErrorInternal(c, "校验银行卡失败")
					return
				}
				if duplicate {
					response.ErrorBadRequest(c, "这张银行卡已经添加过了")
					return
				}
			}
		}
		if err := db.Create(&account).Error; err != nil {
			if message := personalAccountConflictMessage(err); message != "" {
				response.ErrorBadRequest(c, message)
				return
			}
			response.ErrorInternal(c, "创建账户失败")
			return
		}
		audit.Log(db, c, "personal_account_create", "personal_account", account.ID, "新增记账账户")
		account.BalanceCents = account.OpeningBalanceCents
		response.Success(c, account)
	}
}

func handleUpdatePersonalAccount(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil {
			response.ErrorBadRequest(c, "无效的账户 ID")
			return
		}
		existing, err := ownedPersonalAccount(db, c.GetUint("userID"), uint(id), false)
		if err != nil {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "账户不存在")
			return
		}
		var req personalAccountRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			response.ErrorBadRequest(c, "请输入完整账户信息")
			return
		}
		account, err := normalizePersonalAccount(req)
		if err != nil {
			response.ErrorBadRequest(c, err.Error())
			return
		}
		if account.Type == AccountTypeBankCard {
			if strings.TrimSpace(req.CardNumber) != "" {
				if err := prepareBankCard(db, &account, req.CardNumber); err != nil {
					response.ErrorBadRequest(c, err.Error())
					return
				}
				duplicate, err := duplicateCard(db, c.GetUint("userID"), *account.CardFingerprint, existing.ID)
				if err != nil {
					response.ErrorInternal(c, "校验银行卡失败")
					return
				}
				if duplicate {
					response.ErrorBadRequest(c, "这张银行卡已经添加过了")
					return
				}
			} else if existing.Type == AccountTypeBankCard {
				account.Identifier = existing.Identifier
				account.CardFingerprint = existing.CardFingerprint
			}
		} else {
			account.CardFingerprint = nil
		}
		updates := map[string]interface{}{"type": account.Type, "name": account.Name, "institution": account.Institution, "identifier": account.Identifier, "card_kind": account.CardKind, "card_fingerprint": account.CardFingerprint}
		if account.Type == AccountTypeBankCard && account.CardKind == CardKindCredit {
			// 未传账单日 / 还款日时保持原值，避免编辑其他字段把提醒清空。
			updates["billing_day"] = existing.BillingDay
			updates["due_day"] = existing.DueDay
			if req.BillingDay != nil || req.DueDay != nil {
				if err := applyCardDays(&account, req); err != nil {
					response.ErrorBadRequest(c, err.Error())
					return
				}
				updates["billing_day"] = account.BillingDay
				updates["due_day"] = account.DueDay
			}
		} else {
			updates["billing_day"] = 0
			updates["due_day"] = 0
		}
		if req.OpeningBalanceCents != nil {
			openingBalance, err := normalizeOpeningBalance(req.OpeningBalanceCents)
			if err != nil {
				response.ErrorBadRequest(c, err.Error())
				return
			}
			updates["opening_balance_cents"] = openingBalance
		}
		if err := db.Model(&existing).Updates(updates).Error; err != nil {
			if message := personalAccountConflictMessage(err); message != "" {
				response.ErrorBadRequest(c, message)
				return
			}
			response.ErrorInternal(c, "更新账户失败")
			return
		}
		db.First(&existing, existing.ID)
		balances := []PersonalAccount{existing}
		if err := loadPersonalAccountBalances(db, c.GetUint("userID"), balances); err != nil {
			response.ErrorInternal(c, "更新账户失败")
			return
		}
		response.Success(c, balances[0])
	}
}

func handleArchivePersonalAccount(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil {
			response.ErrorBadRequest(c, "无效的账户 ID")
			return
		}
		account, err := ownedPersonalAccount(db, c.GetUint("userID"), uint(id), false)
		if err != nil {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "账户不存在")
			return
		}
		if err := db.Model(&account).Update("archived", true).Error; err != nil {
			response.ErrorInternal(c, "归档账户失败")
			return
		}
		audit.Log(db, c, "personal_account_archive", "personal_account", account.ID, "归档记账账户")
		response.Success(c, nil)
	}
}

func handleRestorePersonalAccount(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, err := strconv.ParseUint(c.Param("id"), 10, 32)
		if err != nil {
			response.ErrorBadRequest(c, "无效的账户 ID")
			return
		}
		account, err := ownedPersonalAccount(db, c.GetUint("userID"), uint(id), false)
		if err != nil {
			response.Error(c, http.StatusNotFound, response.CodeNotFound, "账户不存在")
			return
		}
		if err := db.Model(&account).Update("archived", false).Error; err != nil {
			response.ErrorInternal(c, "恢复账户失败")
			return
		}
		response.Success(c, nil)
	}
}

type cardReminder struct {
	AccountID   uint   `json:"account_id"`
	AccountName string `json:"account_name"`
	Institution string `json:"institution"`
	Identifier  string `json:"identifier"`
	BillingDay  int    `json:"billing_day"`
	DueDay      int    `json:"due_day"`
	// DueDate 是本期待还款的日期（2006-01-02），DaysLeft 为距今天数：
	// 负数表示已逾期，0 表示今天到期，正数表示还有几天。
	DueDate     string `json:"due_date"`
	DaysLeft    int    `json:"days_left"`
	// UnpaidCents 是本期账单周期内累计的净支出（支出减退款/收入），
	// 为 0 表示这一期没有需要还款的消费。
	UnpaidCents int64 `json:"unpaid_cents"`
	Overdue     bool  `json:"overdue"`
}

// clampCardDay keeps a 1-31 day valid inside a month that has fewer days, so
// a card with a 31st due day still gets a due date in February.
func clampCardDay(year int, month time.Month, day int) time.Time {
	if day < 1 {
		day = 1
	}
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, time.Local).Day()
	if day > last {
		day = last
	}
	return time.Date(year, month, day, 0, 0, 0, 0, time.Local)
}

// nextDueOnOrAfter returns the first repayment date on or after today.
func nextDueOnOrAfter(today time.Time, dueDay int) time.Time {
	if dueDay < 1 {
		return time.Time{}
	}
	due := clampCardDay(today.Year(), today.Month(), dueDay)
	if due.Before(today) {
		due = clampCardDay(today.Year(), today.Month()+1, dueDay)
	}
	return due
}

// statementWindowForDue returns the spending window (start, end] whose bill is
// repaid on the given due date.
//
// 规则与信用卡账单一致：账单日当天出账，账单里的消费在还款日之前还清。
// 还款日不早于账单日表示「当月账单、当月还款」（5 日出账、23 日还款）；
// 还款日早于账单日表示「当月账单、下月还款」（20 日出账、次月 8 日还款）。
// 账单日未设置时退化为「上一还款日之后」的粗略窗口，保证提醒仍可用。
func statementWindowForDue(due time.Time, billingDay, dueDay int) (start, end time.Time) {
	if billingDay < 1 {
		return clampCardDay(due.Year(), due.Month()-1, due.Day()), due
	}
	billMonth := due.Month()
	billYear := due.Year()
	if dueDay < billingDay {
		billMonth--
		if billMonth < 1 {
			billMonth = 12
			billYear--
		}
	}
	end = clampCardDay(billYear, billMonth, billingDay)
	start = clampCardDay(billYear, billMonth-1, billingDay)
	// 账单日当天的消费属于本期账单，所以区间末端要算到当天 23:59:59，
	// 否则账单日当天记的账会两头都不算，提醒金额永远是 0。
	end = end.Add(24*time.Hour - time.Second)
	return start, end
}

// statementNetExpense sums what the card actually owes for the window: expenses
// add to the debt and income/refunds subtract from it.
func statementNetExpense(db *gorm.DB, userID, accountID uint, start, end time.Time) (int64, error) {
	var rows []struct {
		Kind  string
		Total int64
	}
	if err := db.Model(&PersonalTransaction{}).
		Select("kind, COALESCE(SUM(amount_cents), 0) AS total").
		Where("user_id = ? AND account_id = ? AND kind <> ? AND occurred_at > ? AND occurred_at <= ?", userID, accountID, KindTransfer, start, end).
		Group("kind").Scan(&rows).Error; err != nil {
		return 0, err
	}
	var net int64
	for _, row := range rows {
		if row.Kind == KindExpense {
			net += row.Total
		} else {
			net -= row.Total
		}
	}
	// 转账到这张卡是还款，冲减欠款；从这张卡转出相当于取现，增加欠款。
	var transfers []struct {
		Direction string
		Total     int64
	}
	if err := db.Model(&PersonalTransaction{}).
		Select("CASE WHEN target_account_id = ? THEN 'in' ELSE 'out' END AS direction, COALESCE(SUM(amount_cents), 0) AS total", accountID).
		Where("user_id = ? AND kind = ? AND (account_id = ? OR target_account_id = ?) AND occurred_at > ? AND occurred_at <= ?", userID, KindTransfer, accountID, accountID, start, end).
		Group("direction").Scan(&transfers).Error; err != nil {
		return 0, err
	}
	for _, row := range transfers {
		if row.Direction == "in" {
			net -= row.Total
		} else {
			net += row.Total
		}
	}
	if net < 0 {
		net = 0
	}
	return net, nil
}

func handleCardReminders(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetUint("userID")
		var accounts []PersonalAccount
		if err := db.Where("user_id = ? AND archived = ? AND type = ? AND card_kind = ?", userID, false, AccountTypeBankCard, CardKindCredit).Find(&accounts).Error; err != nil {
			response.ErrorInternal(c, "获取还款提醒失败")
			return
		}
		today := time.Now()
		today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.Local)
		reminders := make([]cardReminder, 0, len(accounts))
		for _, account := range accounts {
			if account.DueDay < 1 {
				continue
			}
			due := nextDueOnOrAfter(today, account.DueDay)
			start, end := statementWindowForDue(due, account.BillingDay, account.DueDay)
			unpaid, err := statementNetExpense(db, userID, account.ID, start, end)
			if err != nil {
				response.ErrorInternal(c, "获取还款提醒失败")
				return
			}
			if unpaid <= 0 {
				// 本期没有待还金额就不提醒；到期日仍可在账户卡片上看到。
				continue
			}
			daysLeft := int(due.Sub(today).Hours() / 24)
			reminders = append(reminders, cardReminder{
				AccountID: account.ID, AccountName: account.Name, Institution: account.Institution, Identifier: account.Identifier,
				BillingDay: account.BillingDay, DueDay: account.DueDay,
				DueDate: due.Format("2006-01-02"), DaysLeft: daysLeft, UnpaidCents: unpaid, Overdue: daysLeft < 0,
			})
		}
		sort.Slice(reminders, func(i, j int) bool {
			if reminders[i].DaysLeft != reminders[j].DaysLeft {
				return reminders[i].DaysLeft < reminders[j].DaysLeft
			}
			return reminders[i].AccountID < reminders[j].AccountID
		})
		response.Success(c, reminders)
	}
}
