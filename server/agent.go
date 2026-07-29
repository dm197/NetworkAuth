package server

import (
	agentctl "NetworkAuth/controllers/agent"
	"NetworkAuth/middleware"
	"NetworkAuth/models"
	"time"

	"github.com/gin-gonic/gin"
)

// RegisterAgentRoutes 注册代理商后台相关路由
func RegisterAgentRoutes(rg *gin.RouterGroup) {
	agent := rg.Group("/agent")

	// 代理商认证（无需鉴权）
	agent.POST("/login", middleware.RateLimit(10, time.Minute), agentctl.LoginHandler)

	// 需要代理认证的路由组
	authorized := agent.Group("/")
	authorized.Use(agentctl.AgentAuthRequired())
	{
		// 退出登录
		authorized.POST("/logout", agentctl.LogoutHandler)

		// 个人信息
		authorized.GET("/profile", agentctl.ProfileHandler)
		authorized.POST("/change_password", agentctl.ChangePasswordHandler)

		// 代理可用应用列表
		authorized.GET("/apps", agentctl.AgentAppsHandler)

		// 仪表盘
		authorized.GET("/dashboard/stats", agentctl.DashboardHandler)

		// 下级代理管理
		authorized.GET("/subagent/list", agentctl.SubAgentListHandler)
		authorized.POST("/subagent/create", agentctl.RequireAgentPermission(models.PermSubAgentCreate), agentctl.SubAgentCreateHandler)
		authorized.POST("/subagent/recharge", agentctl.RequireAgentPermission(models.PermSubAgentRecharge), agentctl.SubAgentRechargeHandler)
		authorized.GET("/subagent/balances", agentctl.RequireAgentPermission(models.PermSubAgentRecharge), agentctl.SubAgentBalancesHandler)
		authorized.GET("/subagent/card_config/list", agentctl.RequireAgentPermission(models.PermSubAgentConfig), agentctl.SubAgentCardConfigListHandler)
		authorized.POST("/subagent/card_config/save", agentctl.RequireAgentPermission(models.PermSubAgentConfig), agentctl.SubAgentCardConfigSaveHandler)
		authorized.GET("/subagent/permission/list", agentctl.RequireAgentPermission(models.PermSubAgentPermission), agentctl.SubAgentPermissionListHandler)
		authorized.POST("/subagent/permission/save", agentctl.RequireAgentPermission(models.PermSubAgentPermission), agentctl.SubAgentPermissionSaveHandler)

		// 下级代理编辑/重置密码/修改备注/启用禁用/删除
		authorized.POST("/subagent/edit", agentctl.RequireAgentPermission(models.PermSubAgentEdit), agentctl.SubAgentEditHandler)
		authorized.POST("/subagent/reset_password", agentctl.RequireAgentPermission(models.PermSubAgentResetPassword), agentctl.SubAgentResetPasswordHandler)
		authorized.POST("/subagent/update_remark", agentctl.RequireAgentPermission(models.PermSubAgentEdit), agentctl.SubAgentUpdateRemarkHandler)
		authorized.POST("/subagent/set_status", agentctl.RequireAgentPermission(models.PermSubAgentDisable), agentctl.SubAgentSetStatusHandler)
		authorized.POST("/subagent/delete", agentctl.RequireAgentPermission(models.PermSubAgentDelete), agentctl.SubAgentDeleteHandler)

		// 开卡记录（只读，无需权限控制）
		authorized.GET("/card_records", agentctl.CardRecordListHandler)
		authorized.GET("/recharge_records", agentctl.RechargeRecordListHandler)
		authorized.GET("/subagent/card_records", agentctl.SubAgentCardRecordListHandler)

		// 代理卡密列表
		authorized.GET("/cards/list", agentctl.AgentCardListHandler)
		authorized.GET("/cards/packages", agentctl.AgentCardPackagesHandler)
		// 代理卡密操作
		authorized.POST("/cards/create", agentctl.RequireAgentPermission(models.PermCardGenerate), agentctl.AgentCardCreateHandler)
		authorized.POST("/cards/freeze", agentctl.RequireAgentPermission(models.PermCardFreeze), agentctl.AgentCardFreezeHandler)
		authorized.POST("/cards/unfreeze", agentctl.RequireAgentPermission(models.PermCardFreeze), agentctl.AgentCardUnfreezeHandler)
		authorized.POST("/cards/batch_delete", agentctl.RequireAgentPermission(models.PermCardDelete), agentctl.AgentCardBatchDeleteHandler)
		authorized.POST("/cards/delete_batch", agentctl.RequireAgentPermission(models.PermCardDelete), agentctl.AgentCardDeleteBatchHandler)
		authorized.POST("/cards/export", agentctl.AgentCardExportHandler)

		// 账号管理（终端账号）
		authorized.GET("/member/list", agentctl.AgentMemberListHandler)
		authorized.POST("/member/create", agentctl.RequireAgentPermission(models.PermMemberCreate), agentctl.AgentMemberCreateHandler)
		authorized.POST("/member/set_status", agentctl.RequireAgentPermission(models.PermMemberDisable), agentctl.AgentMemberSetStatusHandler)
		authorized.POST("/member/recharge", agentctl.RequireAgentPermission(models.PermMemberRecharge), agentctl.AgentMemberRechargeHandler)
		authorized.POST("/member/deduct", agentctl.RequireAgentPermission(models.PermMemberRecharge), agentctl.AgentMemberDeductHandler)
		authorized.POST("/member/reset_password", agentctl.RequireAgentPermission(models.PermMemberPassword), agentctl.AgentMemberResetPasswordHandler)
		authorized.POST("/member/update_remark", agentctl.AgentMemberUpdateRemarkHandler)
		authorized.POST("/member/clear_bindings", agentctl.RequireAgentPermission(models.PermMemberUnbind), agentctl.AgentMemberClearBindingsHandler)
		authorized.POST("/member/kick", agentctl.RequireAgentPermission(models.PermMemberDisable), agentctl.AgentMemberKickSessionHandler)
		authorized.POST("/member/batch_recharge", agentctl.RequireAgentPermission(models.PermMemberBatchAddTime), agentctl.AgentMemberBatchRechargeHandler)
		authorized.POST("/member/batch_delete", agentctl.RequireAgentPermission(models.PermMemberDelete), agentctl.AgentMembersBatchDeleteHandler)

		// 终端账号数据/绑定
		authorized.GET("/member/bindings", agentctl.AgentMemberBindingsHandler)
		authorized.POST("/member/blacklist", agentctl.RequireAgentPermission(models.PermMemberBlacklist), agentctl.AgentMemberBlacklistHandler)

		// 在线管理
		authorized.GET("/online/list", agentctl.AgentOnlineSessionsHandler)
		authorized.POST("/online/blacklist", agentctl.AgentSessionBlacklistHandler)

		// 拉黑管理
		authorized.GET("/blacklist/list", agentctl.AgentBlacklistListHandler)
		authorized.POST("/blacklist/add", agentctl.AgentBlacklistAddHandler)
		authorized.POST("/blacklist/delete", agentctl.AgentBlacklistDeleteHandler)
	}
}
