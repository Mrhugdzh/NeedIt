# NeedIt

个人版复式记账 APP（MVP）

## 1. 项目目标

`NeedIt` 的目标是先做一个可稳定使用的个人记账系统，满足以下核心需求：

- 自定义科目（资产/负债/收入/费用及其子科目）
- 分类管理（餐饮、交通、工资等分析标签）
- 录入记账（内部按复式分录保存）
- 输出 3 个报表（收支汇总、账户余额、分类占比）

本项目采用 DDD 思路，先保证账务正确性，再逐步扩展体验与报表能力。

## 2. MVP 范围

### 2.1 必做功能

1. 科目管理：新增、编辑、停用、树状展示
2. 分类管理：新增、编辑、停用
3. 交易录入：创建交易、添加分录、过账、作废
4. 报表：
	 - 收支汇总（按月）
	 - 账户余额（按账户）
	 - 分类占比（按费用分类）

### 2.2 暂不纳入 MVP

- 多用户/多组织权限
- 审批流
- 银行自动同步
- 发票识别
- 高级预算与预测

## 3. DDD 领域设计

### 3.1 边界上下文（Bounded Context）

- `LedgerContext`（核心域）
	- 职责：交易、分录、过账、借贷平衡
- `AccountingSetupContext`（支撑域）
	- 职责：科目树、分类、币种等基础配置
- `ReportingContext`（支撑域）
	- 职责：收支汇总、账户余额、分类占比
- `IdentityContext`（通用域，可后置）
	- 职责：个人版可简化为本地单用户

### 3.2 聚合与领域对象

- 聚合根 `Transaction`
	- 状态：`draft` / `posted` / `void`
	- 行为：添加分录、过账、作废
- 实体 `Posting`
	- 字段：`account_id`, `side(debit|credit)`, `amount`
- 聚合根 `Account`
	- 字段：`code`, `name`, `type`, `parent_id`, `is_active`
- 聚合根 `Category`
	- 字段：`name`, `kind(income|expense|transfer)`
- 值对象
	- `Money`, `TransactionDate`, `AccountCode`

### 3.3 核心不变式（Domain Rules）

- 一笔交易至少包含 2 条分录
- 必须满足 $\sum debit = \sum credit$
- `posted` 后不可直接修改分录（只能作废或冲销重建）
- 分录金额必须大于 0，方向由 `side` 表达

## 4. 分层架构（Go）

- `Interface` 层：HTTP Handler / DTO / 参数校验
- `Application` 层：UseCase（`CreateTransaction`、`PostTransaction`、`GetBalanceReport`）
- `Domain` 层：实体、聚合、领域服务、仓储接口
- `Infrastructure` 层：PostgreSQL、`sqlc`、日志与配置

## 5. 目录结构建议

```text
cmd/
	api/
internal/
	ledger/
		domain/
		app/
		infra/
		interfaces/
	setup/
		domain/
		app/
		infra/
		interfaces/
	reporting/
		app/
		infra/
		interfaces/
pkg/
	shared/
tests/
	ledger/
```

## 6. 开发顺序（按 DDD）

### 迭代 1：核心域闭环

- 完成 `Transaction`、`Posting` 聚合行为
- 完成借贷平衡校验
- 先用内存仓储跑通用例

**验收标准**：可在测试中完成“创建草稿 → 添加分录 → 成功过账”。

### 迭代 2：配置域

- 完成科目与分类 CRUD
- 为记账场景提供可选账户和分类

**验收标准**：可配置至少 10 个常用科目，停用规则生效。

### 迭代 3：接口与页面

- 提供交易录入与列表查询 API
- 前端支持新增记账和查看流水

**验收标准**：用户可在 UI 完成一笔完整复式记账。

### 迭代 4：报表 MVP

- 输出 3 个报表（收支汇总、账户余额、分类占比）
- 校验报表结果与分录汇总一致

**验收标准**：同期间内报表与明细对账一致。

## 7. 最小数据模型

- `accounts`：科目表（结构定义）
- `categories`：分类表（统计标签）
- `transactions`：交易主表（凭证头）
- `postings`：分录表（借贷明细）

> 建议始终以 `postings` 作为账务真相来源，报表从分录聚合生成。

## 8. 质量与测试策略

- 领域单元测试优先（不依赖数据库）
- 应用层集成测试覆盖关键流程
- 关键规则回归测试：
	- 借贷不平衡必须失败
	- 过账后禁止直接改分录
	- 报表金额与分录聚合一致

## 9. 下一步

1. 初始化 Go 项目与模块目录
2. 实现 `LedgerContext` 领域模型与测试
3. 增加 PostgreSQL 仓储实现
4. 暴露基础交易 API
