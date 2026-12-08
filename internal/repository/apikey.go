package repository

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
)

const (
	ScopeAll      = "all"
	ScopeAccounts = "accounts"
	ScopePlans    = "plans"
)

// APIKey 是访问密钥。
type APIKey struct {
	ID            int64    `json:"id" gorm:"primaryKey"`
	Key           string   `json:"key" gorm:"uniqueIndex;not null;column:key"`
	Name          string   `json:"name" gorm:"not null;default:''"`
	Enabled       bool     `json:"enabled" gorm:"not null;default:true"`
	ScopeType     string   `json:"scope_type" gorm:"not null;default:'all'"`
	ScopeAccounts []string `json:"scope_accounts" gorm:"serializer:json;type:text"`
	ScopePlans    []string `json:"scope_plans" gorm:"serializer:json;type:text"`
	CreatedAt     string   `json:"created_at" gorm:"not null;default:''"`
}

func normalizeKeyRecord(k *APIKey) {
	if k == nil {
		return
	}
	if k.ScopeType == "" {
		k.ScopeType = ScopeAll
	}
	if k.ScopeAccounts == nil {
		k.ScopeAccounts = []string{}
	}
	if k.ScopePlans == nil {
		k.ScopePlans = []string{}
	}
}

func cleanStringList(items []string) []string {
	out := make([]string, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, raw := range items {
		item := strings.TrimSpace(raw)
		if item == "" || seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

// NormalizeAPIKeyScope 校验并归一化密钥作用域参数。
func NormalizeAPIKeyScope(scopeType string, accounts, plans []string) (string, []string, []string, error) {
	st := strings.ToLower(strings.TrimSpace(scopeType))
	if st == "" {
		st = ScopeAll
	}
	switch st {
	case ScopeAll:
		return ScopeAll, []string{}, []string{}, nil
	case ScopeAccounts:
		clean := cleanStringList(accounts)
		if len(clean) == 0 {
			return "", nil, nil, errors.New("指定账号作用域至少需要选择一个账号")
		}
		return ScopeAccounts, clean, []string{}, nil
	case ScopePlans:
		clean := cleanStringList(plans)
		if len(clean) == 0 {
			return "", nil, nil, errors.New("订阅范围作用域至少需要选择一个订阅套餐")
		}
		return ScopePlans, []string{}, clean, nil
	default:
		return "", nil, nil, errors.New("无效的作用域类型")
	}
}

// IsScoped 判断密钥是否配置了非全量作用域。
func (k *APIKey) IsScoped() bool {
	return k != nil && k.ScopeType != "" && k.ScopeType != ScopeAll
}

// AllowsAccount 判断该密钥作用域是否允许使用指定账号。
func (k *APIKey) AllowsAccount(acct *Account) bool {
	if acct == nil {
		return false
	}
	if !k.IsScoped() {
		return true
	}
	switch k.ScopeType {
	case ScopeAccounts:
		return slices.Contains(k.ScopeAccounts, acct.Email)
	case ScopePlans:
		return acct.SubscriptionPlan != "" && slices.Contains(k.ScopePlans, acct.SubscriptionPlan)
	default:
		return false
	}
}

// GenerateAPIKey 生成随机密钥。
func GenerateAPIKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "sk-" + hex.EncodeToString(b), nil
}

// ListAPIKeys 返回全部密钥。
func ListAPIKeys() []APIKey {
	var out []APIKey
	if err := db.Order("id ASC").Find(&out).Error; err != nil {
		return []APIKey{}
	}
	for i := range out {
		normalizeKeyRecord(&out[i])
	}
	return out
}

// CreateAPIKey 新建密钥。
func CreateAPIKey(name, value, scopeType string, scopeAccounts, scopePlans []string) (APIKey, error) {
	st, accounts, plans, err := NormalizeAPIKeyScope(scopeType, scopeAccounts, scopePlans)
	if err != nil {
		return APIKey{}, err
	}
	if value == "" {
		if value, err = GenerateAPIKey(); err != nil {
			return APIKey{}, err
		}
	}
	k := APIKey{
		Key:           value,
		Name:          name,
		Enabled:       true,
		ScopeType:     st,
		ScopeAccounts: accounts,
		ScopePlans:    plans,
		CreatedAt:     nowUTC(),
	}
	if err := db.Create(&k).Error; err != nil {
		return APIKey{}, err
	}
	normalizeKeyRecord(&k)
	return k, nil
}

// UpdateAPIKey 更新密钥备注和作用域。
func UpdateAPIKey(id int64, name, scopeType string, scopeAccounts, scopePlans []string) (APIKey, error) {
	if id <= 0 {
		return APIKey{}, errors.New("无效的密钥 ID")
	}
	st, accounts, plans, err := NormalizeAPIKeyScope(scopeType, scopeAccounts, scopePlans)
	if err != nil {
		return APIKey{}, err
	}
	var k APIKey
	if err := db.First(&k, id).Error; err != nil {
		return APIKey{}, errors.New("密钥不存在")
	}
	k.Name = name
	k.ScopeType = st
	k.ScopeAccounts = accounts
	k.ScopePlans = plans
	if err := db.Save(&k).Error; err != nil {
		return APIKey{}, err
	}
	normalizeKeyRecord(&k)
	return k, nil
}

// DeleteAPIKey 删除密钥。
func DeleteAPIKey(id int64) int {
	res := db.Delete(&APIKey{}, id)
	if res.Error != nil {
		return 0
	}
	return int(res.RowsAffected)
}

// APIKeyByValue 按密钥值查询已启用的密钥记录。
func APIKeyByValue(value string) *APIKey {
	if value == "" || db == nil {
		return nil
	}
	var k APIKey
	if err := db.Where("key = ? AND enabled = 1", value).First(&k).Error; err != nil {
		return nil
	}
	normalizeKeyRecord(&k)
	return &k
}

// ValidateAPIKey 校验密钥。
func ValidateAPIKey(value string) bool {
	return APIKeyByValue(value) != nil
}
