package models

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ============================================================================
// 常量定义
// ============================================================================

// 代理状态
const (
	AgentStatusDisabled = 0 // 禁用
	AgentStatusEnabled  = 1 // 启用
)

// 代理充值类型
const (
	AgentRechargeTypeRecharge = 0 // 充值
	AgentRechargeTypeDeduct   = 1 // 扣款
)

// 代理价类型
const (
	AgentPriceTypeYuan     = 0 // 按元
	AgentPriceTypeDiscount = 1 // 按折
)

// 代理权限键
const (
	PermCardGenerate = "card.generate"
	PermCardFreeze   = "card.freeze"
	PermCardDelete   = "card.delete"
	PermMemberCreate = "member.create"
	PermMemberDisable = "member.disable"
	PermMemberBlacklist = "member.blacklist"
	PermMemberPassword = "member.password"
	PermMemberUnbind = "member.unbind"
	PermMemberRecharge = "member.recharge"
	PermMemberBatchAddTime = "member.batchaddtime"
	PermMemberDelete   = "member.delete"
	PermSubAgentCreate       = "subagent.create"
	PermSubAgentRecharge     = "subagent.recharge"
	PermSubAgentConfig       = "subagent.config"
	PermSubAgentPermission   = "subagent.permission"
	PermSubAgentEdit         = "subagent.edit"
	PermSubAgentResetPassword = "subagent.resetpassword"
	PermSubAgentDisable      = "subagent.disable"
	PermSubAgentDelete       = "subagent.delete"
)

// AllAgentPermissions 返回全部代理权限键及中文名称。
func AllAgentPermissions() []struct {
	Key  string
	Name string
} {
	return []struct {
		Key  string
		Name string
	}{
		{PermCardGenerate, "卡密生成"},
		{PermCardFreeze, "冻结/解冻"},
		{PermCardDelete, "卡密删除"},
		{PermMemberCreate, "新增用户"},
		{PermMemberDisable, "封停账号"},
		{PermMemberBlacklist, "拉黑账号"},
		{PermMemberPassword, "重置密码"},
		{PermMemberUnbind, "清空绑定"},
		{PermMemberRecharge, "充值/扣减"},
		{PermMemberBatchAddTime, "批量加时"},
		{PermMemberDelete, "删除账号"},
		{PermSubAgentCreate, "下级代理开通"},
		{PermSubAgentRecharge, "下级代理充值"},
		{PermSubAgentConfig, "下级卡密配置"},
		{PermSubAgentPermission, "下级权限设置"},
		{PermSubAgentEdit, "下级编辑信息"},
		{PermSubAgentResetPassword, "下级重置密码"},
		{PermSubAgentDisable, "下级禁用账号"},
		{PermSubAgentDelete, "下级删除账号"},
	}
}

// ============================================================================
// 结构体定义
// ============================================================================

// Agent 代理商表模型。
// 代理由管理员创建（ParentID=0，Level=1）或由上级代理创建（Level>=2）。
// 代理可以使用余额按代理价购买卡密，也可以管理自己及下级代理的卡密和账号。
type Agent struct {
	ID           uint      `gorm:"primaryKey;comment:代理ID，自增主键" json:"id"`
	UUID         string    `gorm:"uniqueIndex;size:36;not null;comment:代理唯一标识符" json:"uuid"`
	ParentID     uint      `gorm:"index;default:0;comment:上级代理ID，0表示管理员直开" json:"parent_id"`
	ParentUUID   string    `gorm:"size:36;index;comment:上级代理UUID" json:"parent_uuid"`
	Username     string    `gorm:"size:64;not null;comment:代理账号" json:"username"`
	Password     string    `gorm:"size:255;not null;comment:密码哈希值" json:"-"`
	PasswordSalt string    `gorm:"size:64;not null;comment:密码加密盐值" json:"-"`
	Balance      float64   `gorm:"not null;default:0;comment:当前余额（元）" json:"balance"`
	Status       int       `gorm:"not null;default:1;comment:状态：0禁用，1启用" json:"status"`
	Level        int       `gorm:"not null;default:1;comment:代理层级：1为管理员直开，2为一级代理开的" json:"level"`
	SortPath     string    `gorm:"size:500;index;default:/;comment:树形排序路径，如/1/3/10/" json:"sort_path"`
	AppUUIDs     string    `gorm:"size:1000;comment:授权应用UUID，逗号分隔" json:"app_uuids"`
	Remark       string    `gorm:"size:255;comment:备注信息" json:"remark"`
	CreatedAt    time.Time `gorm:"autoCreateTime;comment:创建时间" json:"created_at"`
	UpdatedAt    time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

// BeforeCreate 创建前生成UUID
func (a *Agent) BeforeCreate(tx *gorm.DB) error {
	if a.UUID == "" {
		a.UUID = strings.ToUpper(uuid.New().String())
	}
	return nil
}

func (Agent) TableName() string { return "agents" }

// AgentCardConfig 代理卡密配置：每个代理对每个应用的每个卡密套餐的定价。
// MarketPrice 为代理面向客户/下级的售价；AgentPrice 为代理向上级支付的结算价。
type AgentCardConfig struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	AgentID         uint      `gorm:"index;not null;comment:代理ID" json:"agent_id"`
	AppUUID         string    `gorm:"size:36;index;not null;comment:应用UUID" json:"app_uuid"`
	CardPackageID   uint      `gorm:"not null;comment:卡密套餐ID" json:"card_package_id"`
	CardPackageUUID string    `gorm:"size:36;comment:卡密套餐UUID" json:"card_package_uuid"`
	MarketPrice     float64   `gorm:"not null;default:0;comment:市场价（元）" json:"market_price"`
	AgentPrice      float64   `gorm:"not null;default:0;comment:代理价" json:"agent_price"`
	AgentPriceType  int       `gorm:"not null;default:0;comment:代理价类型：0按元，1按折" json:"agent_price_type"`
	Enabled         bool      `gorm:"not null;default:false;comment:是否启用" json:"enabled"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

func (AgentCardConfig) TableName() string { return "agent_card_configs" }

// AgentRechargeRecord 代理充值/扣款记录。
type AgentRechargeRecord struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	AgentID      uint      `gorm:"index;not null;comment:代理ID" json:"agent_id"`
	AgentUUID    string    `gorm:"size:36;index;comment:代理UUID" json:"agent_uuid"`
	Type         int       `gorm:"not null;comment:类型：0充值，1扣款" json:"type"`
	Amount       float64   `gorm:"not null;comment:金额（元，每个应用）" json:"amount"`
	AppUUIDs     string    `gorm:"size:1000;comment:充值应用UUID，逗号分隔" json:"app_uuids"`
	BalanceAfter float64   `gorm:"not null;comment:操作后总余额" json:"balance_after"`
	Operator     string    `gorm:"size:64;comment:操作人" json:"operator"`
	Remark       string    `gorm:"size:255;comment:备注" json:"remark"`
	CreatedAt    time.Time `gorm:"autoCreateTime;index;comment:创建时间" json:"created_at"`
}

// AgentBalance 代理按应用区分的余额。
// 每个代理对每个授权应用有独立的余额，充值时按选择的应用分别入账。
type AgentBalance struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	AgentID   uint      `gorm:"uniqueIndex:idx_agent_app;not null;comment:代理ID" json:"agent_id"`
	AppUUID   string    `gorm:"uniqueIndex:idx_agent_app;size:36;not null;comment:应用UUID" json:"app_uuid"`
	Balance   float64   `gorm:"not null;default:0;comment:应用余额（元）" json:"balance"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

func (AgentBalance) TableName() string { return "agent_balances" }

func (AgentRechargeRecord) TableName() string { return "agent_recharge_records" }

// AgentCardRecord 代理开卡记录：记录代理每次生成卡密的扣费明细。
type AgentCardRecord struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AgentID       uint      `gorm:"index;not null;comment:代理ID" json:"agent_id"`
	AgentUUID     string    `gorm:"size:36;index;comment:代理UUID" json:"agent_uuid"`
	AppUUID       string    `gorm:"size:36;index;comment:应用UUID" json:"app_uuid"`
	CardUUID      string    `gorm:"size:36;comment:卡密UUID" json:"card_uuid"`
	CardPackageID uint      `gorm:"comment:卡密套餐ID" json:"card_package_id"`
	Amount        float64   `gorm:"not null;default:0;comment:扣除金额" json:"amount"`
	Detail        string    `gorm:"size:255;comment:明细说明" json:"detail"`
	Remark        string    `gorm:"size:255;comment:备注" json:"remark"`
	CreatedAt     time.Time `gorm:"autoCreateTime;index;comment:创建时间" json:"created_at"`
}

func (AgentCardRecord) TableName() string { return "agent_card_records" }

// AgentPermission 代理权限：控制代理后台可执行的操作。
type AgentPermission struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	AgentID       uint      `gorm:"index;not null;comment:代理ID" json:"agent_id"`
	PermissionKey string    `gorm:"size:64;not null;comment:权限键" json:"permission_key"`
	Enabled       bool      `gorm:"not null;default:false;comment:是否启用" json:"enabled"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt     time.Time `gorm:"comment:更新时间" json:"updated_at"`
}

func (AgentPermission) TableName() string { return "agent_permissions" }

// ============================================================================
// 辅助函数
// ============================================================================

// EffectiveAgentPrice 计算代理实际支付价格。
// yuan 模式直接返回 agentPrice；discount 模式返回 marketPrice * (agentPrice/10)。
func EffectiveAgentPrice(marketPrice, agentPrice float64, priceType int) float64 {
	if priceType == AgentPriceTypeDiscount {
		return marketPrice * (agentPrice / 5.0)
	}
	return agentPrice
}
