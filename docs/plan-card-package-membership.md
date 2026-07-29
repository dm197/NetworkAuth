# 计划书：卡密套餐

> 状态：**方案已定稿**，尚未实施。

## 一、目标

**卡密套餐**：制卡不再手填时长，改为**选套餐**，面值由套餐决定（时长套餐，面值即到期时长分钟数）。

## 二、现状摸底

- `Card`：`Duration`(分钟，`-1`=永久) / `Status` / `BatchNo` …
- 制卡：`services.BatchCreateCards(appUUID, prefix, randomLen, count, durationMinutes, remark)` —— 手动指定面值
- **卡密面值在 3 处被消费**（`services/member_auth.go`）：
  1. `CardLogin` 首次激活建号
  2. `AccountRegister` 卡密注册
  3. `RechargeByCard` 充值
- 应用采用**时长模式**，面值即到期时长（分钟）

## 三、数据模型

### 新增：`CardPackage`（卡密套餐 = 售卖单元）

| 字段 | 说明 |
|---|---|
| `UUID` / `AppUUID` | 归属应用（已废弃，套餐不再绑定应用） |
| `Name` | 套餐名（如「月卡」「季卡」「永久卡」） |
| `Duration` | 面值分钟数，`-1`=永久 |
| `Status` / `Sort` / `Remark` | 启用禁用 / 排序 / 备注 |

### 改动：`Card`

| 字段 | 说明 |
|---|---|
| `PackageUUID` | 来源套餐，仅作追溯 |

## 四、关键设计：面值**快照**，不是引用

制卡时把套餐的 `Duration` **复制进 Card**，`PackageUUID` 只用于追溯来源。

理由：

1. 套餐后续改面值/改名，**已售出的卡不受影响** —— 否则老卡会凭空变值，是事故。
2. 三处消费逻辑读的仍是 `card.Duration`，**零改动**。

若改成「Card 只存 PackageUUID、消费时查套餐取面值」，则三处消费逻辑全要改，且历史卡会被套餐变更污染。**维持快照。**

## 五、制卡改造

- `BatchCreateCards`：入参 `durationMinutes` → **`packageUUID`**，内部查套餐做**面值**快照
- 制卡表单：时长输入框 → **套餐下拉**（剩：套餐 + 数量 + 前缀 + 随机长度 + 备注）
- 卡密列表：加「套餐」列

## 六、改动清单

| 层 | 文件 | 改动 |
|---|---|---|
| 模型 | `models/card_package.go`（新） | `CardPackage` |
| 模型 | `models/card.go` | +`PackageUUID` |
| 服务 | `services/card_package.go`（新） | 套餐 CRUD |
| 服务 | `services/card.go` | `BatchCreateCards` 改为按套餐制卡 |
| 后台 | `controllers/admin/card_package.go`（新） | 套餐管理接口 |
| 后台 | `controllers/admin/card.go` | 制卡入参改 `package_uuid` |
| 路由 | `server/admin.go` | 注册套餐路由 |
| 前端 | 套餐管理页（新） | CRUD |
| 前端 | 卡密制卡表单 | 改套餐下拉；列表加「套餐」列 |
| 文档 | `docs/app-settings.md` | 套餐说明 |
| 测试 | smoke test | 套餐制卡快照、旧卡兼容 |

## 七、已定默认

- 旧卡（手动制、无套餐）：**保留原面值照常可用**
