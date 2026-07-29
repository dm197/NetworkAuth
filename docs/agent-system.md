# 代理商管理系统

> 代理商（Agent）是独立于管理员和终端用户的角色体系，支持多级代理层级、余额管理、卡密定价配置和权限分配。

## 一、功能概述

### 代理层级

```
管理员
  └── 一级代理（管理员开通）
        └── 二级代理（一级代理开通）
              └── 三级代理（二级代理开通）
              └── ...
```

- **管理员**：创建一级代理，查看全部代理信息，管理所有代理的充值、卡密配置和权限。
- **一级代理**：由管理员开通，可创建下级代理，管理自己及下级的卡密和账号。
- **下级代理**：由上级代理开通，代理价不能低于上级代理的代理价。

### 核心功能

| 功能 | 说明 |
|---|---|
| 开通代理 | 管理员/上级代理创建代理账号，选择所属应用、设置账号密码和备注 |
| 代理充值 | 为代理充值或扣款余额，记录操作日志 |
| 卡密配置 | 为代理配置每个应用的卡密套餐定价（市场价 + 代理价） |
| 权限管理 | 按系统已有权限分配，控制代理可执行的操作 |
| 开卡记录 | 记录所有代理的开卡扣费明细 |
| 代理后台 | 独立的代理商登录后台（`/#/agent/login`），管理下级代理和查看记录 |

## 二、数据库表

### agents（代理商表）

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | uint | 主键，自增 |
| `uuid` | string(36) | 代理唯一标识符 |
| `parent_id` | uint | 上级代理ID，0表示管理员直开 |
| `parent_uuid` | string(36) | 上级代理UUID |
| `username` | string(64) | 代理账号 |
| `password` | string(255) | 密码哈希值 |
| `password_salt` | string(64) | 密码加密盐值 |
| `balance` | float64 | 当前余额（元） |
| `status` | int | 状态：0禁用，1启用 |
| `level` | int | 代理层级：1为管理员直开，2为一级代理开的 |
| `app_uuids` | string(1000) | 授权应用UUID，逗号分隔 |
| `remark` | string(255) | 备注信息 |
| `created_at` | time | 创建时间 |
| `updated_at` | time | 更新时间 |

### agent_card_configs（代理卡密配置表）

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | uint | 主键 |
| `agent_id` | uint | 代理ID |
| `app_uuid` | string(36) | 应用UUID |
| `card_package_id` | uint | 卡密套餐ID |
| `card_package_uuid` | string(36) | 卡密套餐UUID |
| `market_price` | float64 | 市场价（元） |
| `agent_price` | float64 | 代理价 |
| `agent_price_type` | int | 代理价类型：0按元，1按折 |
| `enabled` | bool | 是否启用 |
| `created_at` | time | 创建时间 |
| `updated_at` | time | 更新时间 |

### agent_recharge_records（代理充值记录表）

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | uint | 主键 |
| `agent_id` | uint | 代理ID |
| `agent_uuid` | string(36) | 代理UUID |
| `type` | int | 类型：0充值，1扣款 |
| `amount` | float64 | 金额（元） |
| `balance_after` | float64 | 操作后余额 |
| `operator` | string(64) | 操作人 |
| `remark` | string(255) | 备注 |
| `created_at` | time | 创建时间 |

### agent_card_records（代理开卡记录表）

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | uint | 主键 |
| `agent_id` | uint | 代理ID |
| `agent_uuid` | string(36) | 代理UUID |
| `app_uuid` | string(36) | 应用UUID |
| `card_uuid` | string(36) | 卡密UUID |
| `card_package_id` | uint | 卡密套餐ID |
| `amount` | float64 | 扣除金额 |
| `detail` | string(255) | 明细说明 |
| `remark` | string(255) | 备注 |
| `created_at` | time | 创建时间 |

### agent_permissions（代理权限表）

| 字段 | 类型 | 说明 |
|---|---|---|
| `id` | uint | 主键 |
| `agent_id` | uint | 代理ID |
| `permission_key` | string(64) | 权限键 |
| `enabled` | bool | 是否启用 |
| `created_at` | time | 创建时间 |
| `updated_at` | time | 更新时间 |

## 三、定价规则

### 代理价类型

| 类型 | 值 | 计算方式 | 示例 |
|---|---|---|---|
| 按元 | 0 | 直接使用 `agent_price` 作为结算价 | 市场价100元，代理价20元 → 代理支付20元/张 |
| 按折 | 1 | `market_price * (agent_price / 10)` | 市场价100元，代理价5折 → 代理支付50元/张 |

### 价格约束

- 下级代理的代理价（实际结算价）**不能低于**上级代理的代理价。
- 管理员直开的一级代理无上级约束。
- 代理面向客户/下级的售价为 `market_price`，向上级支付的结算价为 `EffectiveAgentPrice(market_price, agent_price, price_type)`。

### 示例

```
管理员为一级代理A设置：天卡 市场价100元 代理价20元（按元）
  → 一级代理A开卡时支付20元/张

一级代理A为二级代理B设置：天卡 市场价1000元 代理价100元（按元）
  → 二级代理B开卡时支付100元/张给一级代理A
  → 一级代理A的代理价20元 < 二级代理B的代理价100元 ✓（满足约束）
  → 一级代理A每张卡赚取 100 - 20 = 80元差价

二级代理B为三级代理C设置：天卡 市场价2000元 代理价150元（按元）
  → 三级代理C开卡时支付150元/张给二级代理B
  → 二级代理B的代理价100元 < 三级代理C的代理价150元 ✓
  → 二级代理B每张卡赚取 150 - 100 = 50元差价
```

## 四、权限体系

代理创建时初始化全部权限（默认关闭），由管理员/上级代理按需开启。

### 卡密权限

| 权限键 | 名称 |
|---|---|
| `card.generate` | 卡密生成 |
| `card.freeze` | 冻结/解冻 |
| `card.delete` | 卡密删除 |

> 卡密列表（`GET /cards/list`）与卡密导出（`POST /cards/export`）不做权限控制，所有代理均可访问，但数据范围仍限定为本人及下级代理的卡密。

### 账号权限

| 权限键 | 名称 |
|---|---|
| `member.create` | 新增用户 |
| `member.disable` | 封停账号 |
| `member.blacklist` | 拉黑账号 |
| `member.password` | 重置密码 |
| `member.unbind` | 清空绑定 |
| `member.recharge` | 充值/扣减 |
| `member.batchaddtime` | 批量加时 |
| `member.delete` | 删除账号 |

> 账号列表（`GET /member/list`）不做权限控制，所有代理均可访问，但数据范围仍限定为本人及下级代理的账号。

### 下级代理权限

| 权限键 | 名称 |
|---|---|
| `subagent.create` | 下级代理开通 |
| `subagent.recharge` | 下级代理充值 |
| `subagent.config` | 下级卡密配置 |
| `subagent.permission` | 下级权限设置 |
| `subagent.edit` | 下级编辑信息 |
| `subagent.resetpassword` | 下级重置密码 |
| `subagent.disable` | 下级禁用账号 |
| `subagent.delete` | 下级删除账号 |

## 五、API 接口

### 管理后台 API（前缀 `/api/admin/agent`）

需管理员认证（Authorization: Bearer <admin_token>）。

| 方法 | 路径 | 说明 |
|---|---|---|
| GET | `/list` | 代理列表（参数 page/limit/app_uuid/search） |
| POST | `/create` | 开通代理（参数 username/password/app_uuids/remark） |
| POST | `/set_status` | 设置状态（参数 id/status） |
| POST | `/delete` | 删除代理（参数 id） |
| POST | `/recharge` | 充值/扣款（参数 id/type/amount/remark） |
| POST | `/reset_password` | 重置密码（参数 id/password） |
| POST | `/update_remark` | 更新备注（参数 id/remark） |
| GET | `/card_config/list` | 卡密配置列表（参数 agent_id/app_uuid） |
| POST | `/card_config/save` | 保存卡密配置（参数 agent_id/configs[]） |
| GET | `/permission/list` | 权限列表（参数 agent_id） |
| POST | `/permission/save` | 保存权限（参数 agent_id/perms{}） |
| GET | `/card_records` | 开卡记录（参数 page/limit/app_uuid/agent_uuid） |
| GET | `/recharge_records` | 充值记录（参数 page/limit/agent_id） |

### 代理商后台 API（前缀 `/api/agent`）

代理登录无需认证，其他接口需代理认证（Authorization: Bearer <agent_token>）。

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/login` | 代理登录（参数 username/password） |
| POST | `/logout` | 退出登录 |
| GET | `/profile` | 个人信息 |
| POST | `/change_password` | 修改密码（参数 old_password/new_password） |
| GET | `/dashboard/stats` | 仪表盘统计 |
| GET | `/subagent/list` | 下级代理列表 |
| POST | `/subagent/create` | 创建下级代理 |
| POST | `/subagent/recharge` | 下级充值 |
| GET | `/subagent/card_config/list` | 下级卡密配置 |
| POST | `/subagent/card_config/save` | 保存下级卡密配置 |
| GET | `/subagent/permission/list` | 下级权限列表 |
| POST | `/subagent/permission/save` | 保存下级权限 |
| GET | `/card_records` | 开卡记录（含下级） |
| GET | `/recharge_records` | 充值记录 |

### 响应格式

```json
// 成功
{ "code": 0, "msg": "success", "count": 10, "data": [...] }

// 失败
{ "code": 1, "msg": "错误信息", "data": null }
```

## 六、前端页面

### 管理后台

| 路由 | 页面 | 说明 |
|---|---|---|
| `/admin/agents/index` | 代理列表 | 代理管理主页面，包含开通、充值、卡密配置、权限管理 |
| `/admin/agents/records` | 开卡记录 | 所有代理的开卡记录 |

### 代理商后台

| 路由 | 页面 | 说明 |
|---|---|---|
| `/agent/login` | 代理登录 | 代理商登录页面 |
| `/agent/dashboard` | 仪表盘 | 余额、下级代理数、开卡记录数统计 |
| `/agent/subagents` | 下级代理 | 下级代理管理（开通、充值、卡密配置、权限） |
| `/agent/card-records` | 开卡记录 | 代理自身及下级的开卡记录 |
| `/agent/recharge-records` | 充值记录 | 代理的充值/扣款记录 |
| `/agent/profile` | 个人设置 | 修改密码 |

### 首页入口

首页右上角同时显示「管理员登录」和「代理商登录」按钮，代理商点击后跳转至 `/#/agent/login`。

## 七、认证机制

- 管理员和代理商使用**独立的 JWT token**，互不干扰。
- 代理商 token 存储在 localStorage 的 `agent-token` key 中。
- 代理商 JWT 有效期 24 小时，密码变更后自动失效。
- 路由守卫对 `/agent/*` 路径独立鉴权，不与管理员 token 混淆。

## 八、文件清单

### 后端

| 文件 | 说明 |
|---|---|
| `models/agent.go` | 代理数据模型（Agent/AgentCardConfig/AgentRechargeRecord/AgentCardRecord/AgentPermission） |
| `services/agent.go` | 代理业务逻辑（CRUD/充值/配置/权限/认证/开卡扣费） |
| `controllers/admin/agent.go` | 管理后台代理 API |
| `controllers/agent/agent.go` | 代理商后台 API |
| `server/admin.go` | 管理后台路由注册（含代理管理路由组） |
| `server/agent.go` | 代理商后台路由注册 |
| `server/routes.go` | 主路由聚合（注册 AgentRoutes） |
| `database/migrate.go` | 数据库迁移（含代理相关表） |

### 前端

| 文件 | 说明 |
|---|---|
| `src/api/admin/agent.ts` | 管理后台代理 API |
| `src/api/agent/index.ts` | 代理商后台 API（独立 axios 实例） |
| `src/store/modules/agent.ts` | 代理商 Pinia store |
| `src/router/modules/admin/apps.ts` | 管理后台路由（含代理管理菜单） |
| `src/router/modules/agent.ts` | 代理商后台路由模块 |
| `src/router/modules/remaining.ts` | 代理登录路由 |
| `src/router/index.ts` | 路由守卫（代理独立鉴权） |
| `src/views/admin/application/agents/` | 管理后台代理管理页面 |
| `src/views/agent/` | 代理商后台页面 |
| `src/views/home/layout.vue` | 首页布局（含代理商登录入口） |
