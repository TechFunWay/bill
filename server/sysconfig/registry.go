package sysconfig

import (
	"fmt"
	"sort"
	"strconv"

	"smallgo/server/database"

	"gorm.io/gorm"
)

// Scope identifies who a config belongs to: the whole installation (system,
// admin-managed) or an individual user.
type Scope string

const (
	ScopeSystem Scope = "system"
	ScopeUser   Scope = "user"
)

// ValueType describes the syntax of a config value for validation and UI
// rendering.
type ValueType string

const (
	TypeString ValueType = "string"
	TypeBool   ValueType = "bool"
	TypeInt    ValueType = "int"
	TypeSelect ValueType = "select"
)

// appDisplayName is the Chinese name shown to users. The binary is called
// "bill", but that English identifier must never leak into the UI as the
// browser/WebView window title.
const appDisplayName = "账单"

// ConfigDef is the static definition of a registered config key.
type ConfigDef struct {
	Key         string
	Scope       Scope
	Type        ValueType
	Default     string
	Public      bool
	Internal    bool
	Group       string
	Label       string
	Description string
	Options     []string
}

var configRegistry = map[string]ConfigDef{}

// RegisterConfig adds a config definition. It panics on duplicate keys —
// registration happens in init() so a duplicate is a programming error that
// must surface immediately.
func RegisterConfig(def ConfigDef) {
	if _, exists := configRegistry[def.Key]; exists {
		panic(fmt.Sprintf("sysconfig: duplicate config key %q", def.Key))
	}
	configRegistry[def.Key] = def
}

// ListConfigs returns all registered definitions for a scope, sorted by key
// for deterministic output.
func ListConfigs(scope Scope) []ConfigDef {
	defs := make([]ConfigDef, 0)
	for _, def := range configRegistry {
		if def.Scope == scope {
			defs = append(defs, def)
		}
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i].Key < defs[j].Key })
	return defs
}

// GetConfigDef returns the registered definition for a key.
func GetConfigDef(key string) (ConfigDef, bool) {
	def, ok := configRegistry[key]
	return def, ok
}

// isInternalKey reports whether a key is registered as internal-only (never
// exposed through any API listing, never writable via the config API).
func isInternalKey(key string) bool {
	def, ok := configRegistry[key]
	return ok && def.Internal
}

// Validate checks a raw value against the definition's type. Booleans accept
// only "true"/"false" (consumers compare against those exact strings);
// selects accept only one of the declared options.
func Validate(def ConfigDef, value string) error {
	switch def.Type {
	case TypeBool:
		if value != "true" && value != "false" {
			return fmt.Errorf("config %q must be \"true\" or \"false\"", def.Key)
		}
	case TypeInt:
		parsed, err := strconv.Atoi(value)
		if err != nil {
			return fmt.Errorf("config %q must be an integer", def.Key)
		}
		switch def.Key {
		case "log_retention_days":
			if parsed < 0 {
				return fmt.Errorf("config %q must be greater than or equal to 0", def.Key)
			}
		case "login_expiry_days":
			if parsed < 1 || parsed > 365 {
				return fmt.Errorf("config %q must be between 1 and 365", def.Key)
			}
		}
	case TypeSelect:
		for _, opt := range def.Options {
			if value == opt {
				return nil
			}
		}
		return fmt.Errorf("config %q must be one of %v", def.Key, def.Options)
	}
	return nil
}

func init() {
	// 老库里 site_title 曾被写成英文二进制名（bill），会被当成浏览器与手机
	// WebView 的窗口标题。这里一次性改回中文显示名；只动还等于旧默认值的行，
	// 管理员手工改过的标题不覆盖。
	database.Upgrades = append(database.Upgrades, database.Upgrade{
		Version: "0.3.0",
		Name:    "site_title_to_display_name",
		Upgrade: func(db *gorm.DB) error {
			return db.Model(&database.SystemConfig{}).
				Where("key = ? AND value = ?", "site_title", "bill").
				Update("value", appDisplayName).Error
		},
	})

	RegisterConfig(ConfigDef{
		Key: "site_title", Scope: ScopeSystem, Type: TypeString,
		// 默认值必须是中文显示名，不能用 version.AppName——那是二进制的英文名
		// （bill），会直接变成浏览器与手机 WebView 的窗口标题。
		Default: appDisplayName, Public: true,
		Group: "general", Label: "站点标题",
		Description: "显示在浏览器标题和页面头部的站点名称",
	})
	RegisterConfig(ConfigDef{
		Key: "site_description", Scope: ScopeSystem, Type: TypeString,
		Default: "个人与多人共享账单管理", Public: true,
		Group: "general", Label: "站点描述",
		Description: "站点的简短介绍",
	})
	RegisterConfig(ConfigDef{
		Key: "allow_register", Scope: ScopeSystem, Type: TypeBool,
		Default: "true", Public: true,
		Group: "access", Label: "允许注册",
		Description: "允许新用户创建账号",
	})
	RegisterConfig(ConfigDef{
		Key: "require_login", Scope: ScopeSystem, Type: TypeBool,
		Default: "true", Public: true,
		Group: "access", Label: "需要登录",
		Description: "要求访客登录后才能使用应用",
	})
	RegisterConfig(ConfigDef{
		Key: "login_expiry_days", Scope: ScopeSystem, Type: TypeInt,
		Default: "30", Public: true,
		Group: "access", Label: "记住登录有效天数",
		Description: "勾选记住登录后保持登录状态的天数，范围 1–365，新登录生效",
	})
	RegisterConfig(ConfigDef{
		Key: "jwt_secret", Scope: ScopeSystem, Type: TypeString,
		Internal: true,
		Group:    "internal", Label: "JWT Secret",
		Description: "Secret used to sign session tokens (auto-generated)",
	})
	RegisterConfig(ConfigDef{
		Key: "theme_mode", Scope: ScopeUser, Type: TypeSelect,
		Default: "system", Options: []string{"system", "light", "dark"},
		Group: "appearance", Label: "主题模式",
		Description: "界面配色方案",
	})
	RegisterConfig(ConfigDef{
		Key: "log_retention_days", Scope: ScopeSystem, Type: TypeInt,
		Default: "30",
		Group:   "system", Label: "日志保留天数",
		Description: "运行日志自动清理的保留天数，0 表示永久保留",
	})
}
