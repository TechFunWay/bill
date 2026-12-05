package sysconfig

import (
	"testing"

	"smallgo/server/database"
)

// 站点标题默认值必须是中文显示名，不能是英文二进制名——它会直接变成
// 浏览器与手机 WebView 的窗口标题（2026-12-05 用户实测报「标题显示 bill」）。
func TestSiteTitleDefaultIsDisplayName(t *testing.T) {
	db := setupTestDB(t)
	if err := InitDefaultConfigs(db); err != nil {
		t.Fatalf("seed configs: %v", err)
	}
	value, err := GetConfig(db, "site_title", 0)
	if err != nil {
		t.Fatalf("get site_title: %v", err)
	}
	if value != appDisplayName {
		t.Fatalf("site_title = %q, want %q", value, appDisplayName)
	}
}

// 老库里已经存成英文名的 site_title 要被升级改成中文，管理员手工改过的不能覆盖。
func TestUpgradeFixesLegacySiteTitle(t *testing.T) {
	db := setupTestDB(t)
	if err := InitDefaultConfigs(db); err != nil {
		t.Fatalf("seed configs: %v", err)
	}
	// Given: 老版本把 site_title 写成了英文二进制名
	if err := db.Model(&database.SystemConfig{}).
		Where("key = ?", "site_title").Update("value", "bill").Error; err != nil {
		t.Fatalf("seed legacy title: %v", err)
	}
	// And: 另一个被管理员手工改过的标题
	if err := UpdateConfig(db, "site_description", "我的自定义描述", 0); err != nil {
		t.Fatalf("custom description: %v", err)
	}

	// When: 跑一遍升级
	if err := database.RunUpgrades(db, "v0.3.0", database.Upgrades); err != nil {
		t.Fatalf("run upgrades: %v", err)
	}

	// Then: 英文标题被改成中文，自定义内容不动
	title, err := GetConfig(db, "site_title", 0)
	if err != nil {
		t.Fatalf("get site_title: %v", err)
	}
	if title != appDisplayName {
		t.Fatalf("site_title after upgrade = %q, want %q", title, appDisplayName)
	}
	desc, err := GetConfig(db, "site_description", 0)
	if err != nil {
		t.Fatalf("get site_description: %v", err)
	}
	if desc != "我的自定义描述" {
		t.Fatalf("site_description was overwritten: %q", desc)
	}
}
