package security

// 安全问题找回的哈希迁移回归（2026-12-11 随缺陷修复一起补）。
//
// 锁死的行为：
//   1. 只按兼容协议送 answerN_md5、原文留空时，验证通过但绝不覆盖已有答案；
//   2. 原文与 MD5 全空一律不通过（历史脏数据里就算有 bcrypt 空串也不给开门）；
//   3. 存储已是 bcrypt(sha256(原文)) 时，明文验证一次不得把它降级重写；
//   4. 存储仍是历史双 MD5 且拿到原文时，正常升级为 bcrypt(原文)；
//   5. 答案超过 bcrypt 的 72 字节上限：验证照样通过，该题维持历史存储，其余题照常升级。

import (
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"smallgo/server/auth"
	"smallgo/server/database"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

var rawAnswers = [3]string{"First Answer", "第二个答案", "3rd-answer!"}

func openDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: gormlogger.Discard})
	if err != nil {
		t.Fatalf("开库: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.SetMaxOpenConns(1)
	if err := db.AutoMigrate(&database.User{}, &database.SecurityQuestion{}); err != nil {
		t.Fatalf("建表: %v", err)
	}
	return db
}

func seedUser(t *testing.T, db *gorm.DB, username string) database.User {
	t.Helper()
	hashed, err := auth.HashPassword("secret123")
	if err != nil {
		t.Fatal(err)
	}
	user := database.User{Username: username, Password: hashed, Role: "user", Status: 1, AuthVersion: 1}
	if err := db.Create(&user).Error; err != nil {
		t.Fatalf("建用户: %v", err)
	}
	return user
}

func seedQuestions(t *testing.T, db *gorm.DB, userID uint, stored [3]string) {
	t.Helper()
	row := database.SecurityQuestion{
		UserID: userID, Question1: "q1", Answer1: stored[0],
		Question2: "q2", Answer2: stored[1], Question3: "q3", Answer3: stored[2],
	}
	if err := db.Create(&row).Error; err != nil {
		t.Fatalf("建安全问题: %v", err)
	}
}

func loadQuestions(t *testing.T, db *gorm.DB, userID uint) [3]string {
	t.Helper()
	var row database.SecurityQuestion
	if err := db.Where("user_id = ?", userID).First(&row).Error; err != nil {
		t.Fatalf("读安全问题: %v", err)
	}
	return [3]string{row.Answer1, row.Answer2, row.Answer3}
}

// 下面三个函数复刻历史存储格式：框架里的小写 legacyHash 未导出，测试自己实现一份。
func legacyHash(text string) string {
	first := md5.Sum([]byte(text))
	second := md5.Sum([]byte(hex.EncodeToString(first[:])))
	return hex.EncodeToString(second[:])
}

func md5Hex(text string) string {
	sum := md5.Sum([]byte(text))
	return hex.EncodeToString(sum[:])
}

func sha256Hex(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func mustBcrypt(t *testing.T, text string) string {
	t.Helper()
	hashed, err := auth.HashPassword(text)
	if err != nil {
		t.Fatal(err)
	}
	return hashed
}

// TestLegacyStorageUpgradesOnRawVerify 正常迁移路径：历史双 MD5 + 明文答对 → 三题升级。
func TestLegacyStorageUpgradesOnRawVerify(t *testing.T) {
	db := openDB(t)
	user := seedUser(t, db, "alice")
	seedQuestions(t, db, user.ID, [3]string{legacyHash(rawAnswers[0]), legacyHash(rawAnswers[1]), legacyHash(rawAnswers[2])})

	if err := VerifyAnswers(db, "alice", rawAnswers[0], rawAnswers[1], rawAnswers[2], "", "", ""); err != nil {
		t.Fatalf("明文验证应通过: %v", err)
	}
	for i, got := range loadQuestions(t, db, user.ID) {
		if auth.IsLegacyHash(got) || !auth.VerifyPassword(got, rawAnswers[i]) {
			t.Fatalf("第 %d 题应已升级为可验证的 bcrypt: %q", i+1, got)
		}
	}
	before := loadQuestions(t, db, user.ID)
	if err := VerifyAnswers(db, "alice", rawAnswers[0], rawAnswers[1], rawAnswers[2], "", "", ""); err != nil {
		t.Fatalf("二次验证: %v", err)
	}
	if after := loadQuestions(t, db, user.ID); after != before {
		t.Fatal("已是新格式后不应再改动存储")
	}
}

// TestMd5OnlyVerifyNeverOverwritesAnswers 是 2026-12-11 那个高危缺陷的回归：
// 旧实现会把三题写成空串的 bcrypt，正确答案从此永久失效、空串反而能通过验证。
func TestMd5OnlyVerifyNeverOverwritesAnswers(t *testing.T) {
	db := openDB(t)
	user := seedUser(t, db, "alice")
	stored := [3]string{legacyHash(md5Hex(rawAnswers[0])), legacyHash(md5Hex(rawAnswers[1])), legacyHash(md5Hex(rawAnswers[2]))}
	seedQuestions(t, db, user.ID, stored)

	if err := VerifyAnswers(db, "alice", "", "", "", md5Hex(rawAnswers[0]), md5Hex(rawAnswers[1]), md5Hex(rawAnswers[2])); err != nil {
		t.Fatalf("只送前端预处理 MD5 时应通过: %v", err)
	}
	if now := loadQuestions(t, db, user.ID); now != stored {
		t.Fatalf("原文留空时不得改动存储: 期望 %q 实际 %q", stored, now)
	}
	if err := VerifyAnswers(db, "alice", "", "", "", "", "", ""); err == nil {
		t.Fatal("什么都不填不得通过验证")
	}
}

// TestHashProtocolStorageIsNotDowngraded：存储已是 bcrypt(sha256(原文)) 时，
// 明文验证一次不能把它改回 bcrypt(原文)，否则按哈希协议送答的客户端会被永久拒绝。
func TestHashProtocolStorageIsNotDowngraded(t *testing.T) {
	db := openDB(t)
	user := seedUser(t, db, "alice")
	stored := [3]string{mustBcrypt(t, sha256Hex(rawAnswers[0])), mustBcrypt(t, sha256Hex(rawAnswers[1])), mustBcrypt(t, sha256Hex(rawAnswers[2]))}
	seedQuestions(t, db, user.ID, stored)

	if err := VerifyAnswers(db, "alice", rawAnswers[0], rawAnswers[1], rawAnswers[2], "", "", ""); err != nil {
		t.Fatalf("明文验证应通过: %v", err)
	}
	if now := loadQuestions(t, db, user.ID); now != stored {
		t.Fatal("强哈希存储不得被明文验证降级重写")
	}
	if err := VerifyAnswers(db, "alice", sha256Hex(rawAnswers[0]), sha256Hex(rawAnswers[1]), sha256Hex(rawAnswers[2]), "", "", ""); err != nil {
		t.Fatalf("按哈希协议送答仍应通过: %v", err)
	}
}

// TestLongAnswerKeepsLegacyAndPasses：答案超过 72 字节时验证不能被拒，
// 该题维持历史存储，另外两题照常升级。
func TestLongAnswerKeepsLegacyAndPasses(t *testing.T) {
	long := strings.Repeat("答", 25) // 75 字节
	for pos := 0; pos < 3; pos++ {
		t.Run("超长在第"+strings.Repeat("x", pos+1)+"位", func(t *testing.T) {
			db := openDB(t)
			user := seedUser(t, db, "alice")
			stored := [3]string{legacyHash(rawAnswers[0]), legacyHash(rawAnswers[1]), legacyHash(rawAnswers[2])}
			answer := [3]string{rawAnswers[0], rawAnswers[1], rawAnswers[2]}
			stored[pos] = legacyHash(long)
			answer[pos] = long
			seedQuestions(t, db, user.ID, stored)

			if err := VerifyAnswers(db, "alice", answer[0], answer[1], answer[2], "", "", ""); err != nil {
				t.Fatalf("答对了不该因存不下而失败: %v", err)
			}
			got := loadQuestions(t, db, user.ID)
			if got[pos] != stored[pos] {
				t.Fatalf("第 %d 题超长，应原样保留历史存储", pos+1)
			}
			if !auth.VerifyPassword(got[pos], long) {
				t.Fatalf("第 %d 题历史存储不该被动过", pos+1)
			}
			for i := range got {
				if i == pos {
					continue
				}
				if auth.IsLegacyHash(got[i]) || !auth.VerifyPassword(got[i], rawAnswers[i]) {
					t.Fatalf("第 %d 题应已升级为 bcrypt", i+1)
				}
			}
		})
	}
}

// TestWrongAnswersNeverVerifyAndKeepStorage：答错一律拒绝，且不留下任何部分写入。
func TestWrongAnswersNeverVerifyAndKeepStorage(t *testing.T) {
	db := openDB(t)
	user := seedUser(t, db, "alice")
	stored := [3]string{legacyHash(rawAnswers[0]), legacyHash(rawAnswers[1]), legacyHash(rawAnswers[2])}
	seedQuestions(t, db, user.ID, stored)

	for _, bad := range [][3]string{
		{"X", rawAnswers[1], rawAnswers[2]},
		{rawAnswers[0], "X", rawAnswers[2]},
		{rawAnswers[0], rawAnswers[1], "X"},
		{"", "", ""},
		{"x", "", ""},
	} {
		if err := VerifyAnswers(db, "alice", bad[0], bad[1], bad[2], "", "", ""); err == nil {
			t.Fatalf("错误答案竟通过: %q", bad)
		}
	}
	if now := loadQuestions(t, db, user.ID); now != stored {
		t.Fatal("验证失败不得改动存储")
	}
}

// TestVerifyAndResetPasswordWithLegacyAnswers 串起找回全流程：双 MD5 存储 → 答对重置 →
// 新密码可用、旧密码作废、auth_version 递增（旧令牌随之失效）。
func TestVerifyAndResetPasswordWithLegacyAnswers(t *testing.T) {
	db := openDB(t)
	user := seedUser(t, db, "alice")
	seedQuestions(t, db, user.ID, [3]string{legacyHash(rawAnswers[0]), legacyHash(rawAnswers[1]), legacyHash(rawAnswers[2])})
	before := user.AuthVersion

	if err := VerifyAndResetPassword(db, "alice", rawAnswers[0], rawAnswers[1], rawAnswers[2], "", "", "", "newpass123"); err != nil {
		t.Fatalf("找回重置: %v", err)
	}
	var row database.User
	if err := db.First(&row, user.ID).Error; err != nil {
		t.Fatal(err)
	}
	if !auth.VerifyPassword(row.Password, "newpass123") || auth.VerifyPassword(row.Password, "secret123") {
		t.Fatal("新密码未生效或旧密码仍可用")
	}
	if row.AuthVersion != before+1 {
		t.Fatalf("auth_version 应递增：原 %d 现 %d", before, row.AuthVersion)
	}
	for _, got := range loadQuestions(t, db, user.ID) {
		if auth.IsLegacyHash(got) {
			t.Fatal("找回时顺带把历史答案存储升级掉")
		}
	}

	if err := VerifyAndResetPassword(db, "alice", "X", "X", "X", "", "", "", "otherpass1"); err == nil {
		t.Fatal("答案错不该放行重置")
	}
	if err := VerifyAndResetPassword(db, "alice", rawAnswers[0], rawAnswers[1], rawAnswers[2], "", "", "", "123"); err == nil {
		t.Fatal("新密码过短不该放行")
	}
}
