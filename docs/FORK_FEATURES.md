# 二开功能清单（request-audit 分支）

本文件是 `request-audit` 分支相对上游 `Wei-Shaw/sub2api` 的**当前二开全量清单**，按功能分组记录入口、接口、配置、文件和测试。

合并上游时的取舍规则见 [MERGE_RECORDS.md](./MERGE_RECORDS.md) 的「长期上游合并规则」；本文件只描述**现状**，历史过程记录在 MERGE_RECORDS.md。

## 基线与核对方式

| 项 | 值 |
|---|---|
| 最近补录日期 | 2026-12-05（Infini 稳定币链上结算分位尾差容差，见第 18 节；此前 2026-12-02 合并上游 v0.2.27） |
| 上游基线 | `4f41f253f`（版本文件 `0.2.27`，已合并入本分支） |
| 与上述上游基线的共同祖先 | `4f41f253f` |
| 差异规模 | 以以下重新核对命令为准 |

2026-12-02 从 `f53641e53` 合并上游至 `4f41f253f`；`VERSION` 为 `0.2.27`
（此前 2026-11-30 从 `0f6671457` 合并至 `f53641e53`，`VERSION` 为 `0.2.26`；2026-11-25 从 `77cbfe706` 合并至 `0f6671457`，`VERSION` 为 `0.2.25`；
2026-11-18 从 `2e9437877` 合并至 `2af3f1e15`，`VERSION` 为 `0.2.23`）。
这里记录已合并基线，不表示当前远端上游没有更新。

本文件以 `request-audit` 为记录对象；最近一次合并为 `29a482873`，
包含上述上游基线，以及 MCP 授权写权限、授权页写权限默认值收紧和 MCP 后台开关（第 23 节）。仓库没有可访问的 GitHub Wiki remote，
因此本文件和 [MERGE_RECORDS.md](./MERGE_RECORDS.md) 是当前可发布的二开记录。

重新核对清单：

```bash
git fetch upstream
git diff --name-status upstream/main...request-audit   # 全部差异文件
git diff --stat upstream/main...request-audit          # 差异规模
git log --no-merges --oneline upstream/main..request-audit  # 本地提交
```

下一次上游合并前，必须按 `MERGE_RECORDS.md` 的基线校准流程核对
`upstream` remote，并重新计算差异盘点。

v0.2.2 已采用上游模型白名单：旧 `models_list_config` 被重命名为
`model_allowlist`，开启后同时限制模型列表与请求准入。以下历史章节提到的“模型列表
配置”现应按此语义理解。复合分组的 Realtime、Gemini Images 和异步媒体同样经过
白名单检查，校验客户端公开模型名后再执行复合路由；Studio 价格元数据接口保持
只读鉴权访问。部署前应补齐启用白名单分组的图片、视频和语音模型。

v0.2.3 采用上游 `236_group_model_allowlist_repair.sql` 修复旧列残留或新列缺失，
不恢复旧的仅展示语义。Ollama 鉴权、输出限制与账号模型名称修复同样采用上游实现，
独有 Realtime 账号测试和 GPT Image 测试兼容逻辑继续保留。

## 功能一览

2026-12-05 Infini 稳定币通道支持链上结算分位尾差容差：Infini 将 USD 订单折算为链上 USDT/USDC 收款后再折回 `amount_confirmed`（USD）时可能产生 ±$0.01 等微小舍入尾差，履约金额校验对 Infini 放宽有界最小单位容差（`0.2%`，下限 `$0.02`、上限 `$0.50`，极小额不超过 `10%`），到账额度仍按快照发放并在 `ORDER_PAID` / `ORDER_RECOVERED` 审计日志记录 `confirmedAmount` 与 `expectedAmount`；Stripe、支付宝、微信、易支付等法币通道保持分位精确一致。见第 18 节。

2026-11-28 全站界面主题统一为与官网（`web-pigcoder`）及 Studio（`pig-studio`）同源的极简「纸·墨·金」方案 B+：移除全局黄绿 `bg-mesh-gradient` 雾底、明黄 `shadow-glow` 与双色渐变按钮；画布与卡片对齐浅色暖纸（`#fafaf8` / 侧栏 `#f3f2ee` / 暖边 `#e7e5e0`）与深色黑曜午夜蓝（`#0a0f1a` / 侧栏 `#070b14` / 卡片 `#101724` / 边框 `#1f2b40`）；`gray` 仅暖化 `50–300` 保留 `400–950` 原冷灰；`primary` 浅/深底（`50/100/200/700/900/950`）改为暖石与深海中性以与 `amber` 告警语义完全分离，主按钮、全量胶囊开关（含未带 `role="switch"` 的圆角胶囊按钮与 `peer-checked:` 复选框开关）及步骤/勾选圆点采用浅色暖炭墨（`#201f1a`）/ 深色纯白反色（`#f8fafc` + `#0a0f1a`，含暗色按钮内 `.text-white` / `.border-white` 加载转圈自动反色），侧栏激活态保留左侧 `3px` 琥珀金锚点；同步修复 `DataTable.vue`、`SettingsView.vue`、`RelayPulseMatrix.vue`、`AliyunCaptchaWidget.vue` 中写死的暗灰 RGB 色差。字体保持 `Plus Jakarta Sans Variable` + `JetBrains Mono Variable`，并在 `style.css` 补齐 `.stat-value` 等全局 `tabular-nums` 与等宽关闭连字（`font-variant-ligatures: none`）。主要改动集中在 `frontend/tailwind.config.js`、`frontend/src/style.css`、`frontend/src/styles/theme-overrides.css`、`frontend/src/styles/onboarding.css`、`frontend/src/components/common/DataTable.vue` 及少量视图硬编码，合并注意见文末「上游合并冲突高发点」第 8 项。

2026-11-26 全站的数字、货币符号和拉丁字符改用 Plus Jakarta Sans，等宽代码与终端改用
JetBrains Mono，中文仍用系统字体；表格统一启用等宽数字，并补充明暗对比度与首屏字体
预加载优化。纯展示改动，见第 17、21 节。

2026-11-26 新增 OpenAI API Key 账号的「允许同步（非流式）请求」开关：上游拒绝同步请求的
账号取消勾选后，非流式 `/v1/responses` 与 `/v1/alpha/search` 不再调度到该账号，流式请求
不受影响；不增加数据库迁移。见第 20 节。

2026-11-25 合并上游至 `0f6671457`（版本 `0.2.25`），无新增迁移。同日调整登录后模型广场的
版式与字体，补全分组计费信息、长上下文阶梯与分时价的逐模型展开（第 17 节）；Infini 通道
支持 V2（Ed25519）认证，旧版 HMAC 作为过渡保留（第 18 节）。

2026-11-18 合并上游至 `2af3f1e15`（版本 `0.2.23`）：上游新增分组强制 Ultra Fast、渠道
Ultra Fast 倍率及分组日汇总非阻塞重建，带迁移 `251`（两份）与 `252`。二开的 Realtime
音频 token 计费字段迁入上游新的 `OpenAIUsage.billingUsageTokens()`。见合并记录同日条目。

2026-10-31 合并上游至 `d851a3847`（版本 `0.2.19`），并增加账号首输出异常保护与
Telegram 通知；随后完成并发恢复加固及三项时间参数可配置。复用已有临时不可调度，
不增加数据库迁移。默认 30 秒 / 暂停 5 分钟 / 10 分钟窗口，累计 3 次触发，低于
阈值清零。配置、覆盖边界与合并注意见第 19 节；发布验证见合并记录同日条目。

2026-10-23 同步上游 v0.2.18：采用流式中断后的已观测用量结算、OpenAI overload
处理、Vertex service-account 配额、调度快照优化、Grok Fast 定价及账号筛选持久化。
请求审计 ID 与上游结算闭环并存；Realtime 能力投影、音频计费及全部独有功能保留。
新增迁移 `246_enable_gemini_image_generation_groups.sql` 会在部署时把存量 Gemini /
Antigravity 分组的生图开关置为开启，不修改 composite 分组。生图入口统一受开关约束，
含二开的 Gemini Images/异步任务。Go 1.27.3、DOMPurify 3.4.17 与 follow-redirects
1.16.1 安全升级保留。验证状态见本次合并记录，不代表已经部署生产。

2026-10-23 合入侧栏分组、联系我们弹窗和站点配色。用户侧栏为 API、账单、其他，
仪表盘在最上面；管理员管理菜单不动，个人账户区用同一套分组。联系我们默认不显示，
开关打开后以弹窗展示，二维码在后台上传。客服联系方式卡片在系统设置「通用」页最下面。
浏览器标签使用站点名称和 Logo。整站主色为 Logo 的黄和藏青。没有改扣费或支付回调。

2026-10-21 将广场展示与已在本分支的 ¥10 易支付规则放在同一次发布说明里。
余额充值正好 ¥10 的卡仍只走易支付，且必须由后台充值档位自行配置，代码不预置卡片。
模型广场分类名为 Zhipu、Minimax，Image/Video 固定在最后。计价规则只写 `$1 = ¥1`，
分组价 = 官方价 × 分组倍率。图片按 1K/2K/4K 以「/ 张」展示，视频按分辨率以「/ 秒」展示。
模型按 id 里的版本号从新到旧排列。没有改扣费、余额或支付回调。

2026-10-16 同步上游 v0.2.17：采用 EasyPay 回调上游查单确认、退款处理中保留扣减、
订单类型白名单和 Stripe 收款凭据从匹配订单的本地快照读取；原充值档位、固定/百分比
赠送、倍率和 Infini 独立汇率继续保留。采用 Gemini 4 Argon 计价、兼容入口思考档位、
Vertex 重试、GPT-5.5 订阅退役、复合 OAuth 歧义拒绝及 Responses created_at 修复。
请求审计/本地直答、Realtime 音频计费、Gemini Images、媒体 S3、签到及 Studio 均保留。
本轮无数据库迁移、Ent schema 或生成代码变更，验证状态见本次合并记录。

2026-10-13 同步上游 v0.2.16：Gemini 显式缓存及存储计费、分组多语言字段、
Claude Haiku 5.5 适配、Vertex 模型接口、模型级限流及前端交互修复均采用上游实现。
保留请求审计/本地直答、签到、OpenAI Realtime 及音频拆项计费、Gemini Images、
媒体对象存储、Infini 支付及可选百分比充值。既有充值卡片、固定赠送、倍率和
Infini 独立实付汇率不变；未改写既有迁移。验证与上游缓存 TTL 计费疑点见本次合并记录。

2026-10-09 同步上游 v0.2.15：Go 1.27.2 安全升级、动态平台清单与 provider profile、
Cline/Command Code 平台、协议路由和 Claude 计费修复。保留 request-audit、签到、
Realtime、Gemini Images、媒体对象存储、Infini 支付和百分比充值。

2026-10-07 同步上游 v0.2.14：全新安装随机管理员邮箱与密码强度校验、EasyPay 回调防伪造、远程 Codex 目录的 API Key 发现，以及 Vue / source-map-js / xlsx 审计修复。充值到账、套餐卡片、固定赠送、倍率和 Infini 汇率保持不变。

2026-10-07 纳入 PR #12 的可选百分比赠送，默认仍为固定赠送，管理员主动切换后才启用。
PR #8 的空通道标识隐藏同步纳入，既有 Stripe 六标及 USDT 网络标保持不变。

2026-10-02 同步上游 v0.2.13，采用 TypeSafe System One、验证码与重置令牌安全修复、
公开订单验证限流、账号优先级调整、API key 分组排序和用量结算修复。
**按用户明确要求，保留现有支付金额设置、套餐卡片、固定赠送、倍率及 Infini 独立汇率；
不采用上游 v0.2.12 的百分比赠送/折扣阶梯。** 原充值配置继续生效，无需迁移充值规则。
只引入 TypeSafe 平台约束迁移，不引入支付 bonus_amount 字段或对应迁移。


2026-09-30 合并采用上游余额在途预占、复合分组 WS 别名/账号模型归属修复、
风控用户白名单和 Claude 额度重置功能。请求审计/本地直答、Realtime 音频计费与
能力快照、Gemini Images、媒体 S3、签到、Studio 售价接口、支付及模型广场独有
展示继续保留。余额预占默认开启，但独有 OpenAI Realtime 的逐回合 token 路径
未新增预占估算；不得把本次合并描述为所有二开端点均已获得防透支保证。
冲突处理与验证边界见 [本次合并记录](./MERGE_RECORDS.md)。

| 功能 | 后端 | 前端 | 迁移 | config.yaml | 系统设置项 |
|---|---|---|---|---|---|
| 请求审计日志 | ✅ | ✅ | ✅ `154` | — | 4 项 |
| 本地直答（原请求内容拦截） | ✅ | ✅ | — | — | 6 项 |
| Grok 媒体转存对象存储（视频 + 音频） | ✅ | ✅ | — | ✅ `video_storage` | 1 项 |
| Gemini 图像走 Images 管线 | ✅ | — | — | — | — |
| 公开设置缓存与首屏瘦身 | ✅ | ✅ | — | — | — |
| 管理统计自定义日期区间 | ✅ | ✅ | — | — | — |
| 自定义菜单打开方式 | ✅ | ✅ | — | — | 复用 `custom_menu_items` |
| 每日签到（活动） | ✅ | ✅ | ✅ `224` | — | 4 项 |
| Studio 创作台免登录接力 | — | ✅ | — | — | — |
| fork 分支镜像构建 | — | — | — | — | — |
| OpenAI Realtime 语音网关（含语音运营工具） | ✅ | ✅ | ✅ `227`、`228` | — | — |
| 稳定静态 SPA 壳与页面写请求硬化 | ✅ | ✅ | — | — | — |
| Studio 分组模型售价接口 | ✅ | — | — | — | — |
| 可配置充值档位与到账公式（含可选百分比赠送） | ✅ | ✅ | — | — | 4 项 |
| 模型广场侧栏与分类目录 | ✅ | ✅ | — | — | 复用上游模型广场开关 |
| Infini USDT / 稳定币托管收银台 | ✅ | ✅ | — | — | 支付类型 `infini` + 服务商实例 |
| 首输出异常保护与 Telegram 通知 | ✅ | ✅ | — | — | 账号 credentials + `telegram_notification` |
| OpenAI API Key 账号同步请求开关 | ✅ | ✅ | — | — | 账号 extra `openai_sync_upstream_disabled` |
| 全站数字与拉丁字体 | — | ✅ | — | — | — |
| 官网价格与状态对接（模型广场内嵌、状态接口、分组状态页） | ✅ | ✅ | — | — | `group_status_enabled` 1 项 + 环境变量 `SITE_STATUS_ENABLED` |
| MCP 授权申请写权限（`mcp:write` scope） | ✅ | ✅ | — | — | — |
| MCP 后台开关 | ✅ | ✅ | — | 仍需部署 `MCP_PUBLIC_URL` | `mcp_access_enabled` 1 项 |

---

## 1. 请求审计日志

按用户和分组范围记录网关请求体与响应体（各截断 64 KiB），管理后台可分页检索、查看详情并按保留时长清理。默认关闭。

**入口**

- 管理后台 `系统设置 → 网关服务 → 请求审计`：开关、保留时长、分组范围、按邮箱搜索的用户范围。与「本地直答」同组——两者都是针对网关请求的处理策略。
- 管理后台 `用量统计 → 请求审计`：开关打开后才出现的标签页，可查看请求体、响应体、状态码、耗时、账号、用户和 API Key。

**2026-08-20 位置调整**：这两张卡原本在「功能设置」标签页，邻居是模型广场、签到等无关开关，显得孤立。现统一移到「网关服务」。中途曾把审计设置整块搬进用量页的审计标签页（提交 63ce22d57，已 revert）——「看和配在一起」听着合理，但那是一个**全局功能开关**，放进纯看数据的用量页没人想得到去那里找；配套改动（标签页常驻、从 SettingsView 保存负载里摘掉这四个 key）也一并撤销了。

**接口**

```text
GET  /api/v1/admin/request-audit-logs
GET  /api/v1/admin/request-audit-logs/:id
POST /api/v1/admin/request-audit-logs/cleanup?older_than_hours=
```

**系统设置项**：`request_audit_enabled`、`request_audit_retention_hours`、`request_audit_user_scope`、`request_audit_group_scope`。范围为空表示不限；同时配置用户和分组范围时取交集。

**数据库迁移**：`backend/migrations/154_request_audit_logs.sql`（新增 `request_audit_logs` 表，9 个索引）。

**新增文件**

```text
backend/ent/schema/request_audit_log.go
backend/ent/requestauditlog.go
backend/ent/requestauditlog/{requestauditlog,where}.go
backend/ent/requestauditlog_{create,delete,query,update}.go
backend/internal/repository/request_audit_log_repo.go
backend/internal/service/request_audit_log.go
backend/internal/handler/request_audit_capture.go
backend/internal/handler/admin/request_audit_handler.go
backend/migrations/154_request_audit_logs.sql
frontend/src/api/admin/requestAudit.ts
frontend/src/components/admin/usage/RequestAuditPanel.vue
```

**侵入上游的文件**

- 网关埋点：`gateway_handler.go`、`gateway_handler_chat_completions.go`、`gateway_handler_responses.go`、`openai_chat_completions.go`、`openai_gateway_handler.go`（两处 handler 构造函数新增 `requestAuditLogService`、`settingService` 参数）、`ops_error_logger.go`（在 `setOpsSelectedAccount` 回填 account_id）。
- 设置链路：`service/domain_constants.go`、`setting_parse.go`、`setting_update.go`、`setting_gateway_runtime.go`（`GetRequestAuditRuntime` 带 60 秒缓存，读取失败按关闭处理）、`settings_view.go`、`handler/dto/settings.go`、`handler/admin/setting_handler.go`、`setting_handler_update.go`。
- 装配与路由：`server/routes/admin.go`、`handler/handler.go`、`handler/wire.go`、`repository/wire.go`、`service/wire.go`、`cmd/server/wire_gen.go`。
- ent 生成代码：`ent/{client,ent,tx,mutation}.go`、`ent/hook/hook.go`、`ent/intercept/intercept.go`、`ent/predicate/predicate.go`、`ent/migrate/schema.go`、`ent/runtime/runtime.go`。
- 前端新增：`components/admin/usage/RequestAuditPanel.vue`、`components/admin/usage/RequestAuditSettings.vue`、`api/admin/requestAudit.ts`。
- 前端修改：`views/admin/UsageView.vue`（标签页常驻 + 挂载设置组件 + `onRequestAuditSettingsSaved`）、`views/admin/SettingsView.vue`（移除审计卡与其脚本）、`api/admin/settings.ts`、`api/admin/index.ts`、`components/admin/usage/UsageFilters.vue`、`i18n/locales/{zh,en}/dashboard.ts`。

**测试**：`service/request_audit_log_test.go`；`server/api_contract_test.go` 与 4 个 handler 测试因构造函数签名变化被同步修改。前端无测试。

**数据风险**：审计内容可能包含敏感信息，生产只应对必要用户或分组开启，并配置保留时长。

---

## 2. 本地直答（原「请求内容拦截」）

对选中分组的请求先做本地匹配，命中后由本站直接作答，不发给上游模型，因此不消耗上游额度。默认关闭；未选择分组时即使总开关打开也不作答。

**2026-08-20 改名**：原名「请求内容拦截」有误导——它不是挡掉请求，客户端收到的是**正常的 200 应答**，只是内容由本地算出或取自配置。只改了中英显示文案，后端 settings key 仍为 `request_intercept_*`、代码标识符仍为 `requestIntercept*`，改这些要数据迁移，不值当。

**入口**：管理后台 `系统设置 → 网关服务 → 请求内容拦截`（开关、生效分组、`match_content`/`response_content` 规则列表），紧跟在「请求整流器」之后。

2026-08-20 从「功能设置」标签页移到「网关服务」：拦截命中即返回本地响应、根本不请求上游，改变的是**请求怎么被处理**，与整流器、请求转发行为同类；留在功能设置里邻居是模型广场、签到等无关开关。纯模板搬家，表单字段与保存负载未变。分组下拉复用 `SettingsView` 里的 `requestAuditGroups` / `loadRequestAuditGroups`（名字沿用历史，现在只服务拦截），删审计相关代码时**不要连它们一起删**。

**覆盖范围**：OpenAI Chat Completions、Anthropic Messages、OpenAI Responses 三种协议的流式与非流式。不覆盖 Gemini、Images、WebSocket 及其它入口。除精确规则外内置算术题和 Python `print(... + str(...))` 输出识别。

**系统设置项**

| 字段 | 说明 |
|---|---|
| `request_intercept_enabled` | 总开关，默认 `false` |
| `request_intercept_rules` | 规则数组，每条含 `match_content` 和 `response_content` |
| `request_intercept_group_scope` | 生效分组数组，空数组表示不拦截 |
| `request_intercept_keywords` | 旧字段，仅持久化与回显，求值逻辑不使用 |
| `request_intercept_response` | 旧字段，同上 |
| `request_intercept_group_id` | 旧单分组字段，仅兼容历史配置 |

**新增文件**

```text
backend/internal/service/request_intercept.go
backend/internal/handler/request_intercept_response.go
```

**侵入上游的文件**：与请求审计共用同一套设置链路 7 个文件；网关侧在安全审计之后插入 `if handle*RequestIntercept(...) { return }`，涉及 `gateway_handler.go`、`gateway_handler_chat_completions.go`、`gateway_handler_responses.go`、`openai_chat_completions.go`、`openai_gateway_handler.go`。上游自带的 mock 拦截路径 `sendMockInterceptStream/Response` 也加了 `setRequestAuditMocked`，与功能一联动（命中拦截时审计记录标记 `is_mocked = true`）。前端为 `views/admin/SettingsView.vue` 与 `api/admin/settings.ts`。

**测试**：`service/request_intercept_test.go`、`handler/request_intercept_response_test.go`、`handler/admin/setting_handler_auth_source_defaults_test.go`（配置往返用例）、`api_contract_test.go`。

**合并注意**：上游重构设置模块时，拦截配置必须在 `admin/setting_handler.go`、`setting_handler_update.go`、`service/setting_parse.go`、`setting_update.go` 四处同时保留，只保留网关侧实现会导致配置无法持久化。回归用例 `TestSettingHandler_UpdateSettings_RoundTripsRequestInterceptSettings` 必须保留。

---

## 3. Grok 媒体转存对象存储（视频 + 音频）

把已完成的 Grok 媒体转存到一套**独立于图片存储**的 S3 兼容桶：

- **视频**：任务完成后分片流式上传，随后状态查询返回预签名 URL，内容接口 302 重定向到已存视频，不再依赖 xAI 的短时留存。
- **音频（TTS）**：`/v1/tts` 响应写回客户端后，把整段音频异步归档到 `<audio_prefix>yyyy/mm/dd/<请求 ID>.<扩展名>`。

**入口**：管理后台 `系统设置 → 备份 → 对象存储`。上游原本的「异步生图对象存储」卡与二开的媒体卡已在前端合并成**一张卡**：顶部一套共用**凭证**，下面图片 / 视频 / 音频三个类型块，各自的开关、存储桶与 Key 前缀。保存需通过上游已有的 TOTP step-up 校验，保存后即时生效。

**共用的是凭证，不是桶**。同一个 R2/S3 账号下给图片、视频各开一个桶（`sub2-image` / `sub2-video`）是最常见的用法；早先把「存储桶」放进共用块，只要桶名不同就会判成"独立目标"并展开第二套完整凭证表单，那块虽嵌在图片里却和顶层区块长得一样，看上去像是视频的配置而音频什么都没有。改成「凭证共用 + 桶按类型」后，这种配置展开零个额外表单。

**音频没有自己的桶**：音频与视频同属 `video_storage_config`，只能有独立的 Key 前缀，卡片上以提示文案说明。

**合并只在前端，后端零改动零迁移**：图片仍然走上游的 `image_storage_config` + `ImageStorageSettingService`，视频/音频走二开的 `video_storage_config`。一次保存往两个既有接口各写一次；共用模式下把凭证字段（endpoint / region / AK / force_path_style / 新填的 Secret）复制进图片那份配置，**桶与前缀原样不动**。这样图片始终跟随上游演进，我们只维护 UI。

**图片可用另一套凭证**：加载时用 `frontend/src/views/admin/backupObjectStorage.ts` 的 `imageNeedsOwnCredentials` 判断——Secret 从不回传，只能比对可见字段，因此判定刻意保守：任何一项对不上就展开图片自己的凭证块，绝不悄悄把已有部署的图片改指到别的账号。全新安装（图片配置为空）直接跟随共用凭证。

**两种模态相互独立**：只开音频时不建视频转存，只开视频时不归档音频；S3 客户端在任一开关打开时构建。旧设置 JSON 没有 audio 字段，反序列化即为“音频关闭”，无需迁移。

**音频归档是旁路，宁丢不背压**：`AudioOffloadService.Submit` 是 fire-and-forget——响应早已写回、计费早已由 `estimateGrokVoiceAudioUsage` 落定，因此并发上限 4（队满直接丢弃）、goroutine 内 `context.WithoutCancel` + 60 秒超时 + panic recover，任何失败只落一条 `audio_task.offload_failed`（按种类每分钟限频）。S3 挂掉不会影响 TTS 响应内容、状态码或账单。

**测试连接与失败自愈**（2026-08-18 加固）：「测试连接」执行真实探测——HeadBucket 确认桶可达（拿不准时不武断，R2 的对象级令牌常拒 HeadBucket 但可写）→ 写入 `<prefix>.connection-test` → 删除，整体 8 秒超时；失败经 `classifyS3ProbeError` 归类后由接口返回稳定 `code`（`bucket_not_found` / `access_denied` / `unreachable` / `secret_unreadable` / `incomplete`），前端据此显示中英本地化提示，未知错误回退原始信息。配置解析失败**不再缓存**：下次请求自动重试（临时故障自愈，无需重启），失败日志按种类限频每分钟一条、种类变化立即放行；已存 Secret 解密失败显式报错并拒绝用密文签名（存储的 Secret 一定经 Update 加密，解不开即真故障）。

**接口**

```text
GET  /api/v1/admin/backups/video-storage      # media-storage 为同一 handler 的别名
PUT  /api/v1/admin/backups/video-storage
POST /api/v1/admin/backups/video-storage/test
```

**config.yaml 配置块**（`deploy/config.example.yaml` 末尾，`image_storage` 之后）

```yaml
video_storage:
  enabled: false                     # 默认关闭，与 image_storage 完全独立
  endpoint: ""
  region: "auto"
  bucket: ""
  access_key_id: ""
  secret_access_key: ""
  prefix: "videos/"
  force_path_style: false
  presign_expiry_hours: 24
  max_download_bytes: 536870912      # 512 MiB
  audio_enabled: false               # TTS 音频归档，独立于上面的视频开关
  audio_prefix: "audio/"
```

管理后台设置优先于配置文件。前端另有 `reuse_backup_s3` 字段，仅存于系统设置（`video_storage_config`），不在 config.yaml 中。

**新增文件**

```text
frontend/src/views/admin/backupObjectStorage.ts
backend/internal/service/video_offload.go
backend/internal/service/audio_offload.go
backend/internal/service/video_storage_settings.go
backend/internal/repository/video_offload_store.go
backend/internal/repository/video_storage_probe.go
backend/internal/config/video_storage_env_test.go
```

**侵入上游的文件**

- `service/grok_media.go`：状态计费点触发转存，内容路径优先返回已存视频，新增 `writeGrokVideoOffloadRedirect`。
- `service/openai_gateway_service.go`：新增 `videoOffload`、`audioOffload` 字段。
- `service/grok_audio.go`：`ForwardGrokVoice` 在响应写回、计费落定之后插 5 行钩子，仅 `tts` 成功响应触发归档；不碰计费与响应内容。
- `repository/image_storage_s3.go`：`S3ImageStorage` 新增 `UploadVideo`（多段上传）与 `PresignVideo`，实现 `VideoObjectStorage`。
- `service/backup_service.go`：新增 `RegisterS3ConfigInvalidator`，备份 S3 凭据变更时联动重建依赖客户端。
- `service/image_storage_settings.go`：注册失效回调，`resolveLocked` 重构。
- `handler/admin/backup_handler.go`、`server/routes/admin.go`：三个配置接口。
- 装配：`repository/wire.go`、`service/wire.go`、`cmd/server/wire_gen.go`。
- `internal/config/config.go`：新增 `VideoStorageConfig`（含 `audio_enabled` / `audio_prefix`）与对应 viper 默认值；缺默认值时同名环境变量会被静默忽略（`TestConfigKeysAreEnvReachable` 会拦下）。
- 依赖：`backend/go.mod`、`go.sum` 新增 `aws-sdk-go-v2/feature/s3/manager`。
- 前端：`api/admin/backup.ts`、`views/admin/BackupView.vue`（上游图片卡被合进同一张卡）、`i18n/locales/{zh,en}/admin/overview.ts`。
- 根 `Makefile`：`FRONTEND_CRITICAL_VITEST` 追加 `backupObjectStorage.spec.ts`（不加 CI 不会跑这个用例）。

**运行时数据**：转存记录与去重锁存在 Redis（`grok_video_offload:record:v2:`），无数据库迁移。预签名 URL 强制 https。

**测试**：`service/video_offload_test.go`、`service/video_storage_settings_test.go`（含探测分类透传、失败重试、解密失败闭合）、`service/audio_offload_test.go`（key 形态、限流丢弃、失败吞掉）、`service/video_storage_settings_audio_test.go`（新字段 round-trip、旧 JSON 兼容、音频独立开关）、`service/grok_audio_offload_test.go`（S3 故障时响应与 AudioUsage 不变）、`repository/video_offload_store_test.go`、`repository/video_storage_probe_test.go`（错误归类表测）、`config/video_storage_env_test.go`、`service/grok_media_content_test.go`；前端 `views/admin/__tests__/backupObjectStorage.spec.ts`（共用目标判定与字段复制）、`views/admin/__tests__/BackupView.spec.ts` 补了加载调用的 mock。

---

## 4. Gemini 图像走 Images 管线

让 gemini 平台分组也能使用 `/v1/images/generations` 和 `/v1/images/edits`（含异步图片任务）。内部把 OpenAI Images 请求翻译成 Gemini `generateContent`，复用原生转发路径（账号选择、并发、安全审计、按图计费），再把 `inlineData` 映射回 `{data:[{b64_json}]}`，从而自动走上游已有的 S3 转存与预签名链路。

**映射规则**

- prompt → `contents[0].parts[{text}]`；参考图（multipart 与 `data:` URL）→ `parts[{inlineData}]`。
- `size` → `generationConfig.imageConfig.imageSize`，同时是按图计费的档位来源；`aspect_ratio` 透传为 `aspectRatio`。
- `responseModalities` 固定为 `["TEXT","IMAGE"]`。
- 响应 `candidates[].content.parts[].inlineData`（兼容 `inline_data`）→ `data[{b64_json,mime_type}]`；`blockReason` 与非 `STOP` 的 `finishReason` 映射为类型化错误。
- `n` 不映射为 `candidateCount`（部分 Gemini 图像模型对 `candidateCount>1` 返回 400），按实际返回的内联图片计费。

**新增文件**

```text
backend/internal/handler/gemini_images.go
backend/internal/service/gemini_images_adapter.go
```

**侵入上游的文件**：`server/routes/gateway.go`（images 分发新增 `case service.PlatformGemini`）、`handler/image_task_handler.go`（`SetGeminiForwarder`、`supportsPlatform`、执行分支、提交时校验 model 非空）、`handler/wire.go`（`ProvideHandlers` 后置注入 forwarder，规避 Wire 循环依赖）。

**配置与迁移**：无，复用既有 `image_storage.*`。未配置对象存储时异步入口与 openai/grok 一致地整体关闭。

**测试**：`service/gemini_images_adapter_test.go`、`handler/image_task_handler_test.go`、`server/routes/gateway_test.go`。

---

## 5. 公开设置缓存与首屏瘦身

匿名 `/settings/public` 增加 5 秒进程内缓存、并发请求合并和代次防陈旧回填；新增 compact 接口把内联 Logo 与法律正文剥离为带版本号的可长缓存资源。首屏载荷按生产数据由约 145.6 KiB 降至约 5.5 KiB。

**接口**

```text
GET /api/v1/settings/public                                  # 保持完整响应，旧客户端不受影响
GET /api/v1/settings/public/compact
GET /api/v1/settings/public/logo/:revision
GET /api/v1/settings/public/legal/:revision/:document_id
```

**侵入上游的文件**

- 后端：`service/setting_public.go`（缓存、`GetCompactPublicSettings`、`GetPublicLogoAsset`、`GetPublicLoginAgreementDocument`）、`setting_service.go`（缓存字段）、`setting_update.go`、`setting_features.go`（更新后失效）、`handler/setting_handler.go`、`server/routes/auth.go`。
- 前端：`api/auth.ts`、`views/auth/LoginView.vue`、`views/auth/RegisterView.vue`、`views/public/LegalDocumentView.vue`。

**边界**：不支持安全转换的内联 Logo 格式保留原值，避免特殊格式配置后出现 404。

**测试**：`service/setting_service_public_test.go`。前端无测试。

**部署注意**：版本化路径的 Cloudflare 缓存规则只能在部署后启用；部署前缓存工具的 preflight 会因新端点尚未返回 200 而停止，不得提前改线上缓存策略。

---

## 6. 管理统计自定义日期区间

支付概览与账号使用统计支持 `start_date` / `end_date` 自定义区间，取代固定天数按钮。前端默认范围为当天。

**入口**：管理后台 `订单管理 → 支付概览`；管理后台账号管理的 `使用统计` 弹窗。

**接口**：`GET /api/v1/admin/payment/dashboard?start_date=&end_date=`、`GET /api/v1/admin/accounts/:id/stats?start_date=&end_date=`，格式 `YYYY-MM-DD`，保留原 `days` 参数兼容旧调用。支付概览按 `paid_at >= start_date` 且 `paid_at < end_date + 1 天` 统计；待支付订单数仍统计全部待支付，不受区间限制。

**侵入上游的文件**：`service/payment_stats.go`（`GetDashboardStatsByRange`）、`handler/admin/payment_handler.go`、`handler/admin/account_handler.go`；前端 `api/admin/payment.ts`、`api/admin/accounts.ts`、`views/admin/orders/AdminPaymentDashboardView.vue`、`components/admin/account/AccountStatsModal.vue`、`components/common/DateRangePicker.vue`（新增 `align` prop）。

**测试**：无。

---

## 7. 自定义菜单打开方式

自定义菜单项此前一律在站内 iframe 中打开。现在每项可单独选择打开方式，便于把新功能直接挂成一个外部标签页，而不必强行嵌进本站。

**入口**：管理后台 `系统设置 → General → 自定义菜单页面`，每个菜单项新增「打开方式」下拉框。

**三种取值**（存在菜单项 JSON 的 `open_mode` 字段里）

| 值 | 行为 |
|---|---|
| `iframe`（默认） | 站内 iframe 嵌入，与改动前完全一致 |
| `self` | 当前标签页跳转到目标 URL，离开本站 |
| `blank` | 新标签页打开目标 URL |

**兼容性**：字段可省略。改动前保存的菜单项没有 `open_mode`，解析为 `iframe`，行为不变。Markdown 页面（`md:<slug>` 或 `page_slug`）始终在站内渲染，配置界面会把该下拉框置灰。

**两个刻意的设计决定**

1. **三种模式共用 `buildEmbeddedUrl`，参数完全一致**：`user_id`、`token`、`theme`、`lang`、`ui_mode=embedded`、`src_host`、`src_url`。目标页在嵌入和跳转两种形态下拿到的地址相同，因此一个能在 iframe 里跑通的页面，换成新标签页也能直接跑通——这是本功能的实际用途（把已有工具挂成一个外部标签页）。URL 里已有的 query 会被保留，不会被覆盖。
   **代价**：跳转模式会让令牌出现在浏览器地址栏、历史记录和后续 referer 里，这是 iframe 模式没有的暴露面。接收方 origin 与 iframe 模式完全相同（都是管理员配置的那个 URL），变化的只是它对用户自己浏览器的可见性。配置界面用中英文都写明了这一点，并提示只指向自己信任的站点。若将来需要「跳转但不带令牌」，应加一个按项的开关，而不是全局改掉这里。
2. **侧边栏对非 iframe 项渲染 `<a>` 而不是 `router-link`**，让浏览器直接从用户点击完成跳转。若先路由到 `/custom/:id` 再异步 `window.open`，会被弹窗拦截器拦掉。

**兜底**：直接访问 `/custom/:id`（书签、旧链接、菜单项改过打开方式）时，`CustomPageView` 按配置的方式把目标交给浏览器；新标签页被拦截时留在原页面显示既有 iframe 视图，不会变成死路。外部模式但 URL 非 http(s) 时回落到站内路由，显示既有的「URL 未配置」空态。

**涉及文件**

- 后端：`handler/dto/settings.go`（`CustomMenuItem.OpenMode`，管理端保存走结构化 DTO，字段不加会被丢弃）、`handler/admin/setting_handler_update.go`（取值校验）。
- 前端新增：`utils/custom-menu.ts`（模式解析与外链推导）。
- 前端修改：`types/index.ts`、`components/layout/AppSidebar.vue`、`views/user/CustomPageView.vue`、`views/admin/SettingsView.vue`、`i18n/locales/{zh,en}/admin/settings.ts`。

**测试**：`frontend/src/utils/__tests__/custom-menu.spec.ts`（10 例）、`backend/internal/handler/dto/custom_menu_open_mode_test.go`（3 例，锁定字段在管理端保存与公开设置过滤两条链路上不丢失）。

**未改动**：CSP `frame-src` 仍然收录全部菜单项 URL（`GetFrameSrcOrigins`），包括已改为跳转的项。多授权一个 origin 无害，且菜单项改回 iframe 时不会因为 CSP 漏配而白屏。

---

## 8. 每日签到（活动）

把原本外挂在独立项目（pay-sub2api）里的签到功能内置进来，不再为一个签到单独跑一个容器。用户每天可签到一次，获得配置区间内的随机余额奖励。

**入口**：管理后台 `系统设置 → 功能开关 → 活动 → 每日签到`（含发放汇总）；用户端在**页面头部余额左侧**的签到徽章，悬浮展开面板，受 `checkin_enabled` 开关控制。「活动」是本次新建的分区，邀请返利在视觉上一并归入其中，后续新增活动继续追加到该分区。

**接口**

```text
GET  /api/v1/user/checkin   # 当月日历 + 累计统计 + 余额
POST /api/v1/user/checkin   # 签到；请求体仅在开启人机验证时需要
```

两个接口注册在 `routes/user.go` 的 authenticated `/user` 组内，因而自动获得 JWT 鉴权、面板限流与审计日志。功能关闭时返回 404。

**系统设置项**

| 字段 | 说明 |
|---|---|
| `checkin_enabled` | 总开关，默认 `false` |
| `checkin_min_amount` | 单次奖励下限，默认 `0.1` |
| `checkin_max_amount` | 单次奖励上限，默认 `0.3` |
| `checkin_captcha_enabled` | 签到是否要求人机验证，默认 `false` |

金额在管理端保存时夹到 `(0, 1000]` 且保证 `min <= max`；读取侧解析失败会回落到默认区间。

**数据库迁移**：`backend/migrations/224_user_checkin_records.sql`（新增 `user_checkin_records` 表）。原为 `222`，因与上游 `222_group_usage_daily_rollups.sql` 撞号，于 2026-08-15 合并 v0.1.177 时改名。

**管理端发放汇总**：设置卡片里直接显示「今日发放 / 本月发放 / 累计发放」及对应人次，接口 `GET /api/v1/admin/checkin/stats`。数字长在金额区间输入框旁边，是为了让管理员在决定要不要调区间时不必换页面查账。该接口**在功能关闭时照常返回历史数据**——关掉开关不该让已发生的支出从管理端消失。统计走一条带 `FILTER` 的聚合查询，三个口径取自同一时间点；明细可在余额变动记录里按 `checkin` 类型筛选。

**三个关键设计**

1. **判重靠数据库唯一索引，不靠先查后写**。`UNIQUE(user_id, checkin_date)` 是唯一权威判重点：并发双击时两个请求都会尝试插入，只有插入成功的那一个才继续加余额，另一个拿到唯一约束冲突并被翻译成 `CHECKIN_ALREADY_DONE`。
2. **签到记录、加余额、余额流水三者同事务**。参考项目里踩过的坑是「入账失败却把这天标记成已签到」，用户既没拿到钱也不能重试。这里三步在同一个 ent 事务内完成，任一失败整体回滚，于是「今天已签」「余额已到账」「余额记录里查得到」三者永远一致。
   余额流水写进 `redeem_codes`（类型 `checkin`），因为管理端「余额变动记录」正是由该表与邀请返利流水归并而成，管理员手动充值也是这么落记录的。类型独立于 `balance`/`admin_balance`，因此 `SumPositiveBalanceByUser` 不会把签到算进「累计充值」——与第 3 条同一个考量。
   流水插入走仓储内的原生 SQL 而非 `redeemCodeRepo.Create`：后者用构造时注入的 client、不认事务上下文，在事务里调用会让记录游离于事务之外，回滚时余额没加而记录留下，恰好破坏这里要保证的闭环。
3. **奖励用 `crypto/rand` 而非 `math/rand`**。金额直接变成余额，可预测的随机序列意味着可以挑时机签到。取样以「分」为单位取整数随机数，避免浮点取样后四舍五入越界。

**不新建 Ent schema**：`user_checkin_records` 与 `user_affiliates` 一样是纯迁移 + 裸 SQL 仓储，通过项目已启用的 `sql/execquery` feature 在 ent 事务内执行原生 SQL。这样省掉一次 `go generate ./ent` 带来的大量生成代码 diff。

**验证码**：走 `AuthService.VerifyCaptcha` 而不是 `VerifyActionCaptchaIfEnabled`——后者只认腾讯/阿里，站点只配了 Turnstile 时会静默放行，那样这个开关就名不副实。前端验证码组件只在用户点击签到后才挂载，避免每个打开页面的人都被挑战一次。

**涉及文件**

- 后端新增：`migrations/224_user_checkin_records.sql`、`service/checkin_service.go`、`repository/checkin_repo.go`、`handler/checkin_handler.go`。
- 后端修改（设置链路，与既有开关同一套路）：`service/domain_constants.go`、`setting_parse.go`、`setting_update.go`、`setting_public.go`、`setting_features.go`、`settings_view.go`、`handler/dto/settings.go`、`handler/setting_handler.go`、`handler/admin/setting_handler.go`、`setting_handler_update.go`、`setting_handler_audit.go`；装配 `repository/wire.go`、`service/wire.go`、`handler/wire.go`、`handler/handler.go`、`cmd/server/wire_gen.go`、`server/routes/user.go`。
- 前端新增：`components/layout/HeaderCheckin.vue`（签到入口后来从独立页面改成顶栏面板，原 `views/user/CheckinView.vue` 已删除）。
- 前端修改：`components/layout/AppHeader.vue`（挂载签到面板，签到后刷新余额）、`components/admin/user/UserBalanceHistoryModal.vue` 与 `views/user/RedeemView.vue`（余额流水识别 `checkin` 类型；签到发放的兑换码是内部随机串，不向用户展示）、`types/index.ts`、`stores/app.ts`、`utils/featureFlags.ts`、`api/user.ts`、`api/admin/settings.ts`、`router/index.ts`、`components/layout/AppSidebar.vue`、`views/admin/SettingsView.vue`、`i18n/locales/{zh,en}/{common,dashboard,admin/settings}.ts`。

**上游 PR 状态（2026-08-15）**：已按 [MERGE_RECORDS.md](./MERGE_RECORDS.md) 的「向上游提 PR 的基线校准」流程，从上游 `c204d33b0` 切出只含签到的分支 `feat/daily-checkin`（已推送 `origin`，**尚未提 PR**，先自用观察）。本分支的迁移已改名为 `224_user_checkin_records.sql`（原 `222` 与上游 `222_group_usage_daily_rollups.sql` 撞号）。上游 v0.1.178 又新增了 `224_user_platform_quotas_add_cn_providers.sql`，同号不冲突——`migrations_runner.go` 的 `schema_migrations` 以**文件名**为键，上游自身也有三个 `028_*`，两条改的又是不同的表。真正提 PR 前应重新 rebase 到当时的 `upstream/main` 并完整重跑验证。

**测试**：`service/checkin_service_test.go`（随机金额区间/取整/退化区间/两端可达、按用户按日期判重、流水写入失败时三者一并回滚、成功路径三者齐落）；`server/api_contract_test.go` 的设置契约快照同步了新字段。

---

## 9. fork 分支镜像构建

`.github/workflows/fork-docker-build.yml`（`[FORK] Build & Push Docker Image`）是唯一的 CI 二开，上游 workflow 均未改动。

- 触发：push 到 `main` / `cc` / `gy` / `request-audit`，或手动触发并可指定 tag。其中 `cc` 和 `gy` 在 `origin` 上已不存在，触发条件形同虚设，可在下次改动该 workflow 时一并删除。
- 镜像：`${DOCKER_HUB_USERNAME}/sub2api`，标签 `main → latest`、`request-audit → request-audit`；每次推送三个标签 `:<branch>`、`:<branch>-<short_sha>`、`:<branch>-build-<UTC 时间戳>`。
- 版本号优先取 `git describe --tags --match 'v*'`，回落读 `backend/cmd/server/VERSION`。

当前 Docker Hub 用户名为 `llpig` 时，本分支镜像为 `llpig/sub2api:request-audit`：

```yaml
sub2api:
  image: llpig/sub2api:request-audit
  container_name: sub2api
  restart: unless-stopped
  mem_limit: 5g
```

```bash
docker compose pull sub2api
docker compose up -d sub2api
```

### 各分支镜像标签对照

| 分支 | 镜像标签 | 说明 |
|------|----------|------|
| `main` | `<DOCKER_HUB_USERNAME>/sub2api:latest` | 主线同步上游后的默认部署镜像 |
| `cc` | `<DOCKER_HUB_USERNAME>/sub2api:cc` | 分支在 `origin` 上已不存在，标签形同虚设 |
| `gy` | `<DOCKER_HUB_USERNAME>/sub2api:gy` | 同上 |
| `request-audit` | `<DOCKER_HUB_USERNAME>/sub2api:request-audit` | 本分支部署镜像 |

切换镜像标签时，先确认 `docker-compose.yml` 里的 `image` 已改好，再执行上面的 pull 与 up。

---

## 10. Studio 创作台免登录接力

公开路由 `/connect/studio`，把本站会话接力给外部的 Studio（创作台）站点，实现「已登录 sub2 即秒进创作台」。

**行为**：已登录时带当前 access token 跳到 `https://chat.pigcode.ai/studio?token=<token>`（Studio 侧的 `?token=` 入口会落盘并复验）；未登录时带 `?sso=miss` 弹回 Studio 自己的账号密码登录页，**不劫持到本站登录页**。网关菜单 iframe、独立 tab、官网首页入口统一指向本路由；Studio 侧无会话时也会跳来探测。

**为什么是公开路由**：挂 `requiresAuth` 会让未登录用户被本站登录页拦住，破坏「弹回 Studio 登录页」的语义，所以 `meta.requiresAuth: false`，由页面自己判断有没有 token。token 从 `authStore.token` 取，store 尚未初始化时回落读 `localStorage` 的 `auth_token`。

**注意**：`STUDIO_URL` 是写死的常量，换域名要改代码；token 通过 URL query 传递，会进入浏览器历史与 Studio 侧的访问日志。

**涉及文件**：前端新增 `views/ConnectStudioView.vue`；修改 `router/index.ts`（新增 `ConnectStudio` 路由）。无后端改动、无迁移、无设置项。

---

## 11. OpenAI Realtime 语音网关（/v1/realtime 直通 + 语音运营工具）

把 OpenAI 公开 Realtime 语音接入网关：`GET /v1/realtime` 按分组平台分流——grok 分组沿用上游的 xAI 语音直通（按分钟计费，未改动），**openai 分组新增 WS 直通**，事件双向原样透传，按每个 `response.done` 的 token 用量逐回合计费，连接时长不收费。配套补齐运营链路：分组开关、账号能力、audio token 计费维度、语音型号进默认模型表、账号 Realtime 连通性测试。对接方为 Pig Studio 工作台语音页（2026-08-19 上线，两轮特性分支合并 `84519d1f6` 与 `64db9a319`，过程见 MERGE_RECORDS.md 同日条目）。

**入口**

- 分组编辑（openai 与 composite 平台）：「OpenAI Live」区块下新增**允许访问 Realtime 语音（/v1/realtime）**开关（`groups.allow_realtime`，默认关；非 openai/composite 平台保存时强制清零，与 `allow_live` 同门禁）。
- 账号编辑（openai + API Key）：「端点能力」新增 **Realtime 语音（/v1/realtime）**。显式开通制：`credentials.openai_capabilities` 未配置或未含 `realtime` 的账号**不参与**语音调度；OAuth/Codex 订阅号一律不支持（没有公开 realtime WS 通道）。
- 账号测试（openai）：测试模式新增**实时语音 Realtime（WS /v1/realtime）**——真实拨号 `{base_url}/v1/realtime?model=…`，收到 `session.created` 判定该密钥可用所选模型；收到 `error` 事件（模型不存在/无权限）按失败上报原文；零 token 消耗。模型下拉自动收敛为 `gpt-realtime*`。仅 API-Key 账号。
- 分组「模型列表配置」候选：openai 增 `gpt-realtime-2.1` / `gpt-realtime` / `gpt-realtime-mini`，grok 增 `grok-voice-latest`。**必须进默认模型表，只加候选不够**：`/v1/models` 自定义清单的兜底 source 来自 `DefaultModels`，不在表内的型号即使被勾选也会被过滤掉。grok 分组带账号时 `/v1/models` 经默认映射键自动含语音型号，可不配清单。

**接口**

```text
GET /v1/realtime?model=gpt-realtime-2.1     # WS upgrade；另有无前缀别名 /realtime
Authorization: Bearer sk-...                 # 仅支持请求头；不支持 WS 子协议鉴权
```

- 协议：OpenAI Realtime GA 事件协议双向 JSON 直通，**无白名单、无改写**；`session.update` 全量透传（voice / turn_detection / transcription / instructions / max_output_tokens / tools）。上行帧必须是合法 JSON，坏帧断连。
- 模型以 query 为准（网关拼上游 URL 时强制覆盖 model），一个连接一个模型；`session.update` 里改 model 会透传但计费仍按 query 模型。
- 升级前 HTTP 错误：426 缺 Upgrade 头；401 无效 key；403 分组未开开关；404 平台不支持；402/429 余额配额（带 `Retry-After`）；429 用户并发（`users.concurrency`，跨全部请求类型共享）；503 分组内没有勾选 realtime 能力的 API-Key 账号。升级后上游故障：WS close 1011。
- 上游选择：账号 `base_url` 为空直连 `wss://api.openai.com/v1/realtime`；配置 `base_url` 即对接第三方 OpenAI 兼容中转（与 Responses 转发同一套 `validateUpstreamBaseURL` + `buildOpenAIEndpointURL` 约定，https→wss 换 scheme）。
- 复合分组：`GET /v1/realtime` 与 `/realtime` 从 `?model=` 调用既有复合路由解析器，按解析结果分派 OpenAI 或 Grok。公开模型别名留在请求审计，`upstream_model` 用于实际选号、上游 WS URL 与计费；缺少模型或无法解析时保持 404，不隐式猜测平台。复合分组必须开启 `allow_realtime`；普通 Grok 分组保持原有准入。`allow_live` 只控制独立的 Live/WebRTC 接口，与本接口无关。
- 选号诊断：失败日志事件 `openai_realtime.pool_diagnosis` 同时输出原始组账号的 `sched=` 与真实候选池的 `elig=`。`elig=false` 必带同源 `elig_reason=`，由生产资格谓词直接返回，覆盖账号总/日/周配额、模型级限流、全局/临时冷却、过期、模型与能力限制、自动暂停、compact 与利润门；避免出现 `sched=ok`、`elig=false` 却无法继续归因的盲区。常用值包括 `account_quota_exceeded_{total,daily,weekly}`、`model_rate_limited`、`account_rate_limit_active`、`account_temporarily_unschedulable`。

**计费**

- 每个 `response.done` 落一条 usage：`request_id = openai_realtime:<response.id>`；`OpenAIWSMode` 置位使 RecordUsage 直接采用该 id 作幂等键，避免同会话多回合被请求级 id 去重合并成一条。
- token 口径与 RecordUsage 互斥拆桶对齐：`input_tokens` 为含缓存总量；`AudioInputTokens` 记非缓存音频子集、`AudioCacheReadTokens` 记缓存音频子集、`AudioOutputTokens` 记音频输出子集（`OpenAIUsage` 新增三字段）。
- 计费管道新增 audio 维度（完全照 image 先例）：`LiteLLMModelPricing` / `LiteLLMRawEntry` 解析 `input/output_cost_per_audio_token` 与 `cache_read/creation_input_audio_token_cost`（read 缺档回退 creation 档——`gpt-realtime` 条目用后者表达缓存音频价，litellm 数据怪癖）；`ModelPricing` 增三个音频单价（为 0 时回退文本价，杜绝 $0 计费）；`UsageTokens` / `CostBreakdown` / `computeTokenBreakdown` 音频拆项；分组倍率照常叠加。
- `usage_logs` 新增 `audio_input_tokens` / `audio_input_cost` / `audio_output_tokens` / `audio_output_cost`：audio 从 input/output 桶拆出、费用从 input/output_cost 拆出，`total_cost` 口径不变。
- 价格表补 `gpt-realtime-2.1` 条目（沿用 `gpt-realtime-2` 官方价：文本 $4/$16、音频 $32/$64、缓存 $0.4，均为每百万 token）。
- Grok 语音计费不变：按连接分钟 × 分组 `audio_realtime_price_per_min`（默认 $0.05）× 倍率，观察到音频事件才计费。

**迁移**：`227_add_group_allow_realtime.sql`、`228_usage_log_audio_tokens.sql`。
usage_logs 的 INSERT/SELECT 使用统一列布局，目前为 68 列（v0.2.21 起含上游缓存写入 TTL 两列），固定尾序为
`upstream_request_id, session_id, native_compaction_v2, cache_creation_30m_tokens, cache_creation_12h_tokens, audio_input_tokens, audio_input_cost, audio_output_tokens, audio_output_cost, created_at`。
`usage_log_session_id_unit_test.go` 守护测试锁定列数、参数类型与尾序；后续加列必须同步
该测试与 `usage_log_repo_insert.go` 顶部注释列出的全部调用点。此处指读写语句列序，
不是数据库表的物理列序。

**新增文件**

```text
backend/internal/handler/openai_realtime.go (+_test)
backend/internal/service/openai_realtime.go (+_test)
backend/internal/service/billing_service_audio_test.go
backend/internal/service/account_test_service_openai_realtime_test.go
backend/migrations/227_add_group_allow_realtime.sql
backend/migrations/228_usage_log_audio_tokens.sql
.github/workflows/entgen.yml
```

`entgen.yml`：本机不跑构建的约定下，`ent/schema` 变更推分支后由 CI 执行 `go generate ./ent`，有 diff 自动以 `[skip ci]` 提交回分支，再跑 build + 全量单测。`workflow_dispatch` 对不在默认分支上的 workflow 无法注册，故用分支 push 触发（分支名过滤，复用时改 `branches` 列表）。

**侵入上游的文件**

- 路由：`server/routes/gateway.go` 两处 `GET /realtime` 闭包按 `getGroupPlatform` 分流（grok / openai / 404）；复合路由中间件仅对 `/realtime`、`/v1/realtime` 两个 GET 读取 query model，其他 GET 的既有跳过行为不变。这是本功能对上游路由文件的侵入点。
- 能力：`service/account.go` 新增 `OpenAIEndpointCapabilityRealtime` 常量与 `SupportsOpenAIEndpointCapability` 的 case（apikey-only + 显式勾选；未加 case 的新能力会命中 `default: return false` 被全量排除）。
- 计费：`service/billing_service.go`、`service/pricing_service.go`、`service/openai_gateway_service.go`（`OpenAIUsage`）、`service/openai_gateway_usage.go`、`service/usage_log.go`。
- usage_logs 列序全家：`repository/usage_log_repo_insert.go`（argTypes / prepare args / 8 个列清单 / 2 处 `$N` 占位符尾）、`usage_log_repo_query.go`（select 常量 + scan）、`usage_log_session_id_unit_test.go`、`usage_log_repo_request_type_test.go`。
- 分组开关全链路：`ent/schema/group.go`（生成代码由 entgen workflow 产出）、`service/group.go`、`repository/group_repo.go`、`repository/api_key_repo.go`（**`GetByKeyForAuth` 的分组字段投影，漏加会在真实流量上静默为 false**）、`service/api_key_auth_cache.go` + `_impl.go`（快照双向投影）、`service/admin_group.go` + `admin_group_duplicate.go`、`service/admin_service.go`、`handler/admin/group_handler.go`、`handler/dto/types.go` + `mappers.go`（用户侧 `/api/v1/groups/available` 也会带出 `allow_realtime`，与 `allow_live` 同暴露面）。
- 账号测试：`service/openai_compact_probe.go`（mode 常量与归一化）、`service/account_test_service.go`（realtime 分支 + `testOpenAIRealtime`，复用 `grokWSDialer` 注入点与 `openAIWSHandshakeError` 错误展开）。
- 默认模型表：`pkg/openai/constants.go`、`pkg/xai/models.go`（注意 grok 默认账号映射会自动为语音型号生成恒等键与 `xai/`、`x-ai/`、`grok/` 前缀别名）。
- 价格资源：`resources/model-pricing/model_prices_and_context_window.json`（`gpt-realtime-2.1` 条目）。
- 前端：`views/admin/GroupsView.vue`（Realtime 开关：create/edit 模板 + 默认值/重置/编辑回填/三处平台 watcher）、`components/account/{Create,Edit,BulkEdit}AccountModal.vue`（能力勾选；「默认集则删键」的判定从 `length === 2` 改为显式默认集比对，防止 `{chat, realtime}` 组合被误删）、`components/admin/account/AccountTestModal.vue`（realtime 测试模式 + 模型下拉收敛 + 切换重置 watch）、`types/index.ts`、`i18n/locales/{zh,en}/admin/{accounts,overview}.ts`。
- 测试夹具：`server/api_contract_test.go`（`groups/available` 契约补 `allow_realtime`）、`repository/migrations_schema_integration_test.go`（新列断言）、`service/admin_service_group_test.go`（非 openai 平台清零断言）。

**测试**：`service/openai_realtime_test.go`（usage 抽取含缓存音频扣减、URL 构造直连/中转/带 v1 后缀、计费 request_id、能力门禁四象限）、`service/billing_service_audio_test.go`（音频拆项、倍率、缺价回退文本价、无音频时行为不变）、`service/account_test_service_openai_realtime_test.go`（拨号 URL/鉴权、base_url 中转、error 事件判失败、OAuth 拒绝、握手 401 展开、模式归一化）、`handler/openai_realtime_test.go`（分组门禁）。注意 service 层账号测试文件需 `//go:build unit` 标签（helper 定义在带标签的 grok 测试文件里）。

**对接方**：Pig Studio 工作台语音页——浏览器 → Studio Nitro 后端（持分组密钥，纯转发）→ 本网关。Studio 侧配置 `MEDIA_GROUP_VOICE_OPENAI` / `MEDIA_GROUP_VOICE_GROK`（分组 id）。接口契约（仅请求头鉴权、全量透传、query 定模型、错误码语义、计费口径、并发语义）已双侧钉死并有测试锁定。

**选号资格判定改为同源返回原因**：`service/openai_gateway_scheduling.go` 原本的
`isOpenAICompatibleAccountEligibleForRequestBeforeProfit` 只返回 bool，现改为调用
`openAICompatibleAccountEligibilityReason`，让生产判定与诊断日志走同一条路径。
2026-08-21 排查 realtime 503 时，只有布尔值的日志无法定位；补出 `elig_reason=capability_mismatch`
才锁定根因（调度快照丢 `openai_capabilities`）。**别为了"精简"把它改回只返回 bool。**

**账号能力位的配套改动**（realtime 是显式开通能力，默认集合里没有它）：
`service/openai_bulk_account_settings.go` 的能力枚举加入 `realtime`；
`service/api_key_auth_cache_impl.go` 在鉴权缓存快照里携带 `AllowRealtime`，
否则命中缓存的请求读不到分组的 realtime 开关；前端
`components/account/{Create,Edit,BulkEdit}AccountModal.vue` 三处能力下拉加入该项。
`repository/scheduler_cache.go` 的调度 metadata 白名单必须保留
`credentials.openai_capabilities`；桶快照读取的是精简 metadata 而非完整账号，漏投影会造成
数据库账号显示 `cap=true`、真实候选池却以 `capability_mismatch` 淘汰同一账号。
**注意**：未勾选时保存会回落为默认两项，批量编辑时尤其容易把已开通的账号改回去。

**已知边界**

- composite 复合分组的 realtime 已支持 query model 路由到 OpenAI/Grok；TTS 虽然请求体带 model，但 Grok handler 的复合准入尚未开放，`GET /custom-voices*` 又没有模型可供路由，两者仍未纳入本次范围。
- 音频内容不经文本安全审计（现有审计链只覆盖文本）；`session.update` 文本可审但当前与 grok 直通保持一致未挂钩。
- Live（WebRTC/Codex 订阅号通道）与本功能无关，仍为零计费（上游 TODO，`service/openai_live.go` 内注释）。
- `gpt-realtime-2.1` 价格按 `gpt-realtime-2` 官方价填写，如上游价格表后续收录该型号，以上游同步为准。

## 12. 稳定静态 SPA 壳与页面写请求硬化（2026-08-19）

生产镜像使用 `-tags embed` 内嵌前端。此前后端会把公开设置和 CSP nonce
注入每个 `index.html` 响应，且 SPA 回退没有限制 HTTP 方法；攻击者对
`POST /login`、`POST /register` 或任意不存在页面路径写请求时，可能拿到
`200 index.html`，既浪费源站资源，也掩盖真实路由的错误。此次改动将前端壳
与运行时配置解耦，并把写请求交还给正常路由。

### 行为

- `backend/internal/server/router.go` 使用 `web.NewStaticFrontendServer()`。
  `index.html` 不再注入 `window.__APP_CONFIG__`、公开设置或请求级 CSP nonce。
- `frontend/src/main.ts` 在挂载前发起已有的公开设置请求，最多等待 2.5 秒；
  超时只延后设置加载，不阻塞整个页面，响应稍后仍由 store 合并。旧版带注入
  配置的壳仍兼容 `initFromInjectedConfig()`。
- `backend/internal/web/static_cache.go` 为静态壳生成基于内容的稳定 ETag，
  使用 `public, max-age=60, must-revalidate`。版本化 `/assets/*` 的
  `immutable` 缓存策略保持不变；未改动支付、SSE、WebSocket、API body 或
  认证链路。
- 静态壳不含内联脚本，因此响应发送前会移除通用中间件生成但已无用途的
  CSP nonce；其余 CSP 来源、Turnstile、支付脚本和安全指令保持不变。这样
  HTML 与 CSP 响应头都可由边缘短时缓存，不会复用请求级 nonce。
- `backend/internal/web/embed_on.go` 和 `embed_off.go` 只允许 `GET`/`HEAD`
  回退到 SPA 壳。`POST`、`PUT`、`PATCH`、`DELETE` 等方法调用 `c.Next()`，
  由注册的 API/错误处理器决定响应，不再返回假成功的 HTML。

### 影响与部署边界

- 不新增数据库迁移、设置项、Redis 数据或文件卷；不要求重建 PostgreSQL/
  Redis。该变更尚未在生产机编译、构建镜像、重启服务或修改 Cloudflare。
- 发布必须由 GitHub Actions 构建并推送不可变镜像，再按既有流程只更新
  `sub2api` 容器。不要在生产机执行 `go build`、`docker build` 或本地依赖安装。
- 本次代码与远端最新基线同时包含上游迁移；部署前仍需按项目的迁移检查流程确认
  应用容器是否需要执行迁移，绝不能通过删除数据卷或重建数据库来“更新”。

### 定向测试

- `backend/internal/web/embed_test.go`：稳定壳的 ETag、缓存头、无运行时注入，
  以及写方法不会吞掉已注册的 `/login` 路由。
- `backend/internal/web/static_cache_test.go`：ETag 稳定性和 GET/HEAD 方法边界。
- `backend/internal/web/static_cache_test.go`、`embed_test.go`：静态壳 CSP 不再
  携带请求级 nonce，同时保留外部脚本来源。
- 推送后由 CI 执行后端 unit、前端 typecheck/测试和镜像构建；本生产机只做
  `git diff --check` 等静态检查。

---

## 13. 复合分组的异步图片与媒体模型传播（2026-08-21）

复合分组的同步 Images 入口原本已经由 `getGroupPlatform()` 使用请求上下文中的
`ResolvedTargetPlatform` 分派，不需要新增路由 helper。本分支只修复解析结果在后续
消费端丢失的两类真实问题：

- `AsyncImageHandler.Submit` 使用 `effectiveAPIKeyPlatform()`，因此已解析到 OpenAI、
  Grok 或 Gemini 的 composite 请求可以创建异步任务。后台任务通过
  `context.WithoutCancel` + `Request.Clone` 保留 target platform、公开模型和上游模型，
  不会在请求返回 `202` 后丢失路由决定。
- Grok 图片/视频使用 `ResolvedUpstreamModel` 选号并改写实际上游请求；JSON 与
  multipart 都覆盖。模型处理顺序固定为「复合路由 upstream model -> Grok 端点内建
  归一化 -> 账号级 model_mapping」，公开模型仍保留用于调用方归因。
- Gemini Images 使用公开模型写运营诊断字段，使用 `ResolvedUpstreamModel` 构造内部
  Gemini generateContent 路径，避免 multipart 中未改写的公开别名进入上游 URL。

改动没有新增数据库迁移、设置项或 Redis key，也没有改变非 composite 分组。未解析到
具体平台的 composite 请求继续 fail closed。TTS、custom voices 以及
web/x search 的无模型请求不在本节能力范围内；这些入口仍需独立的端点能力路由设计，
不能隐式选择任意供应商。

对应测试覆盖三种目标平台的 JSON/multipart 异步提交、后台 context 保留、Gemini
上游模型选择，以及 Grok multipart 下复合路由映射与账号映射的组合顺序。

侵入点位于上游文件 `handler/image_task_handler.go`、`handler/gemini_images.go`、
`handler/grok_media.go` 与 `service/grok_media.go`；刻意不修改路由热文件
`server/routes/gateway.go`。后续合并上游时，应保留“消费 resolved target/upstream
model”的语义，具体函数结构以上游为准。

---

## 14. Studio 分组模型售价接口（2026-08-21）

Studio 的媒体模型菜单不再需要维护一份独立价格常量。网关提供两条认证边界明确、
响应一致的只读接口：

```text
GET /v1/sub2api/model-pricing                 # Authorization: Bearer <分组 API key>
GET /api/v1/groups/:id/model-pricing          # Authorization: Bearer <面板 JWT>
```

API-key 入口只读取该 key 绑定的分组，不接受客户端指定 group id；JWT 入口复用
`GetAvailableGroups`，只允许当前用户实际可绑定的活动标准组、已授权专属组或具有有效
订阅的订阅组。两者均返回 `Cache-Control: no-store`，不受模型广场开关影响。

响应枚举 `groups.model_pricing` 中全部显式模型规则以保留真实匹配优先级。图片价格单位为
USD/image，档位固定为 `1K` / `2K` / `4K`；视频价格单位为 USD/second，档位固定为
`480p` / `720p` / `1080p`。两者已经应用当前用户分组倍率以及
`image_rate_independent` / `video_rate_independent` 选择。

OpenAI Realtime 是 token 计费例外：接口默认解析内置清单里的 `gpt-realtime*`，也接受
重复的 `?model=` 或逗号分隔的 `?models=` 查询（合计最多 32 个，只接受名称含
`realtime` 的非通配模型）。解析链与真实扣费一致，为 Group → Channel → LiteLLM →
Fallback；只有 audio input、audio output、audio cache-read 三个专用价格均可确定时，
才把该模型标记为 `displayable=true`。该投影只对已开启 `allow_realtime` 的 OpenAI 或
composite 分组生效：

```json
{
  "billing_mode": "token",
  "displayable": true,
  "unit": "token",
  "prices": {
    "audio_input": 0.000032,
    "audio_output": 0.000064,
    "audio_cache_read": 0.0000004
  }
}
```

三项均为 USD/token，并已应用当前用户分组倍率、当前高峰倍率与渠道分时倍率；Studio
只能用对应 token 数直接相乘，不能再次乘倍率。任一专用档缺失时接口不拿可能随上下文
变化的文本 token 价格冒充音频价，而是让模型保持缺席/不可展示。

Grok 分组的音频兜底价格放在顶层 `audio`（其他平台不返回这些项），固定契约如下：

```json
{
  "grok_realtime": {"unit":"minute","source":"group","prices":{"default":0.08}},
  "tts": {"unit":"million_characters","source":"default","prices":{"default":15}},
  "stt": {"unit":"hour","source":"default","prices":{"default":0.1}}
}
```

Composite 当前只打通了按模型路由的 Realtime，且同样要求 `allow_realtime=true`，所以
只返回 `audio.grok_realtime`；其 TTS/STT handler 仍 fail closed，在真正接通前不返回
这两项价格，避免 Studio 展示无法调用的能力。原生 Grok 分组返回上面的三项。

管理端 GroupsView 的语音价格卡现对 Grok 与 composite 分组均可见，创建和编辑表单都能
填写三个 `audio_*` 字段；composite 卡片不会显示 Grok 专用的 `search_price_per_1k`。
其中 OpenAI Realtime 的三档 token 价格仍应在逐模型定价卡配置；composite 当前只有
Realtime 已接通，TTS/STT 字段先作为兼容后续复合语音端点的可保存配置，端点未开放前不
会产生可调用的 TTS/STT 计费路径。

`source=group` 表示后台显式配置，`source=default` 表示使用网关实际计费的默认价；显式
配置 0 会以 `source=group` 和价格 0 返回，语义为免费。这三种按量音频价只应用当前
用户分组基础倍率，不应用仅属于 token 请求的高峰因子。若某模型命中
`billing_mode=per_request` 的显式模型规则，该规则优先于顶层音频兜底；由于脱离请求
类型无法安全解释 per-request 单位，该模型仍为 `displayable=false`，消费方必须显示
「价格以实际扣费为准」。

接口不返回渠道、账号、内部 pricing source/id 或其他分组配置；可展示金额就是当前
实际扣费使用的销售价格，不是另行公开一份成本表。

契约 `schema_version=1`：`price_scope=effective`、`prices_include_multiplier=true`；
`multipliers` 同时返回 `resolved_group` / `token` / `image` / `video`，`observed_at` 是本次
解析高峰和渠道分时价格的 UTC 时间；
`models` 是以模型名或后缀 `*` 前缀规则为 key 的对象，规则标记 `match_type=exact|prefix`；
prefix 规则额外返回从 0 开始的全量规则 `priority`，数值越小越先匹配，exact 始终优先于
prefix。成功响应中某个模型缺席表示接口没有可安全展示的有效价格；请求失败使用非 2xx。
旧客户端可以忽略新增的 `audio`、`multipliers.token` 与 `observed_at` 字段，原有图片/视频
结构不变。

API-key 路径与 `/v1/sub2api/billing` 一样属于只读计费元数据：仍执行 Key、用户、分组和
IP 鉴权，但不执行余额、配额、过期或订阅消费检查，也不刷新 `last_used_at`。该例外只对
精确 GET 路径生效。

实现新增 `service/group_model_pricing_catalog.go` 与
`handler/group_model_pricing.go`，并向两个 handler（含 `handler/api_key_handler.go`）
注入既有 `ModelPricingResolver`；
对上游的侵入点为 `routes/gateway.go` 和
`routes/user.go` 各增加一条 GET 路由，外加 `server/middleware/api_key_auth.go`
把只读计费元数据端点放进"只鉴权、不执行计费"的白名单（与 `/v1/usage`、异步生图任务
查询同类：额度耗尽的 Key 也应当能查到自己要付多少钱）。无数据库迁移、设置项或 Redis key。

测试覆盖老板当前七个媒体模型的价格表、OpenAI Realtime 三档音频 token 价格、Grok
Realtime/TTS/STT 的配置/默认/显式免费语义、token 高峰倍率与按量音频倍率隔离、查询
边界、图片/视频独立倍率、用户专属倍率、档位默认价回退、全量通配优先级、不可直接展示
的 per-request 规则、API-key/JWT 两条成功链路，以及 JWT 对未授权专属组的 404 防泄露。

---

## 15. 复合分组下的图片档位计费（运营须知，非代码）

三家上游对"分辨率"的支持完全不同，界面看起来一样，实际语义不一样：

| 平台 | `size` 到底做什么 | 依据 |
|---|---|---|
| gpt-image | **原样透传给 OpenAI**，真正决定输出尺寸 | `internal/service/openai_images.go` |
| gemini | 走原生 `v1beta`，档位在 `imageConfig.imageSize`，真正生效 | `internal/service/gemini_images_adapter.go:122` |
| **Grok** | **转发前被删掉**，只用于计费归档 | `internal/service/grok_media.go:1226` `sanitizeGrokMediaForwardBody` |

**Grok 那条必须记住**：xAI 的图片接口不接受 `size`，网关的 `sanitizeGrokMediaForwardBody` 会在转发前 `sjson.DeleteBytes(body, "size")`。所以 Grok 的输出尺寸由模型自己决定，界面上那个 1K/2K/4K 选择器**只影响按哪一档计费，不改变产出**。

**因此 Grok 的三档价格必须保持同值**（2026-08-21 老板拍板）。否则就变成"用户随手选中哪档就付多少钱，而选择根本不影响他拿到什么"——既说不通，出账目纠纷时也极难解释。调价时**三个字段要一起改**。

`size` 的归档规则见 `internal/service/image_billing_size.go`：既认档位名（`1k`/`2k`/`4k`），也认常见像素串，其余按最长边归档；**`"auto"` 和空值归档失败，兜底为 2K**。这解释了为什么"Auto 比例 + 选 4K"会按 2K 计费——Studio 侧已针对 gpt-image 禁用了该组合并明示，Grok 因三档同价不受影响。

---

## 16. 可配置充值档位与到账公式（2026-09-09）

上游充值页是快捷金额 + 自定义输入。本分支改成后台可配置的档位卡片，并在余额订单上快照到账额。上游 `docs/PAYMENT.md` / `docs/PAYMENT_CN.md` 不写这些行为，说明只放在本文件。

**到账公式（服务端为准）**

```text
固定模式到账 USD = round(充值面额 × 余额充值倍率 + 该档位赠送 USD, 2)
```

- 倍率始终参与换算。某个档位填写赠送，不会让其他匹配档位改走「实付 + 赠送、跳过倍率」。
- 赠送额是明确的 USD，不是「到账 USD」覆盖字段。需要完全自定义到账额时，应另做配置，而不是靠「别的档位有没有赠送」切换算法。
- 未匹配任何档位的金额只做倍率换算，不加赠送。
- 用户身份来自登录态；客户端只提交档位金额和支付方式，赠送由服务端按当前配置计算。
- 创建订单时把到账额写入 `payment_orders.amount`，实付写入 `pay_amount`。之后改档位或倍率不会追溯旧订单。
- 回调仍核对实付金额；到账走既有兑换码 / 履约幂等。重复回调不得再次加余额。

**可选百分比赠送（2026-10-02 实现，2026-10-07 纳入 request-audit）**

后台支付设置新增「充值赠送方式」，默认 `fixed`（原固定赠送），主动选 `percentage`
并保存才启用百分比。两种赠送不叠加，切换保留充值卡片、固定赠送和百分比档位。
百分比模式下卡片固定赠送输入暂时禁用，卡片金额、名称和描述仍可编辑。

```text
门槛依据 = 原始充值人民币面额（不是 Infini 实付美元）
基础到账 USD = round(充值面额 × 余额充值倍率, 2)
赠送 USD = round(基础到账 USD × 最高达标档位百分比 / 100, 2)
总到账 USD = 基础到账 USD + 赠送 USD
```

只取最高达标门槛的一档，不累计；未匹配或未配置档位不赠送。例：门槛 200、比例 20%，
充值 ¥200、倍率 0.14，基础到账 $28.00、赠送 $5.60、总到账 $33.60。
Infini 仍独立按 `充值面额 / USDT 汇率` 加手续费计算实付；其他通道和订阅逻辑不变。
本功能不提供折扣，不迁移订单表，不修改验签、迟到账、履约、退款及返佣机制。

配置键 `RECHARGE_BONUS_MODE` / `RECHARGE_BONUS_TIERS`（元素为
`{min_amount, bonus_percent}`）；综合设置 API 使用 `payment_recharge_bonus_mode` /
`payment_recharge_bonus_tiers`。最多 20 档，门槛不重复且非负，百分比 0–1000，
门槛及比例最多两位小数。门槛最高 9,999,999,999.99；百分比模式到账总额也不得超过此值，
或小于等于 0。百分比模式拒绝超过两位小数的原始充值面额。
固定模式仍使用原算法及原舍入规则。存储损坏的百分比配置会阻止充值，不自动换回固定赠送。

卡片使用后端计算的 `credit` / `bonus`；确认框优先显示最新报价 `bonus_amount`。
订单快照追加 `bonus_mode`、`bonus_percent`、`bonus_amount` 供审计，实际到账继续使用
下单时冻结的 `amount`。修改模式、档位、倍率都不重算旧订单。

回归用例覆盖固定兼容、门槛与舍入、配置保存/切换、Infini/支付宝/Stripe/Airwallex
实付不变、订阅不参与赠送、旧订单实付校验及重复回调；后台与用户页面测试登记在 CI 白名单。
本机不构建或执行测试，验证通过 GitHub Actions 完成。百分比功能经 PR #12 纳入发布，部署仍使用最终提交的镜像；合并记录不表示已更新线上容器。

**入口与配置**

- 管理后台 `系统设置 → 支付设置`：`payment_balance_recharge_multiplier`、`payment_balance_recharge_packages`。
- 用户页 `/purchase` 充值 Tab：档位卡片 → 确认框先选支付方式（同一栏可以混 CNY/USD）→ 独立确认后下单。
- `GET /api/v1/payment/checkout-info` 返回带 `credit` / `bonus` 的档位列表，供前端展示；下单仍只传金额。
- 余额充值面额正好 ¥10 时只允许易支付。这张卡由后台充值档位自己配置，代码不预置、也不自动补卡片。全局最低充值额和易支付单笔最低额都不挡住已配置的 ¥10 卡。其他面额拒绝易支付，继续走 Stripe、Infini，以及站点原本开启的官方支付宝 / Airwallex。方式限额带 `provider_key`，用来区分易支付支付宝和官方支付宝；订阅不受这条规则影响。到账仍走原公式。

**关键文件**

```text
backend/internal/service/payment_amounts.go
backend/internal/service/recharge_packages.go
backend/internal/service/payment_order.go
backend/internal/handler/payment_handler.go
frontend/src/components/payment/rechargePackages.ts
frontend/src/views/user/PaymentView.vue
frontend/src/components/payment/RechargePackageGrid.vue
frontend/src/components/payment/RechargeCheckoutDialog.vue
frontend/src/components/payment/RechargePackageSettingsEditor.vue
```

**资金与 UX 边界**

- `paymentMethodLane` 只区分 USDT/加密通道与其他方式；RMB 栏里仍可能同时有支付宝 CNY 和 Stripe USD。
- 确认框比档位卡片更宽、留白更大。支付方式按钮用透明底，露出支付宝 / Stripe / Infini 等彩色 logo，不再铺满品牌实色。
- 到账行只展示倍率后的基础额度；档位卡片和确认框共用同一套赠送徽章，中文 `+$2.99+送`，英文 `Extra $2.99`。底部「支持」品牌行居中。卡片不再把「获得额度」写两遍。
- 人民币栏的「支持」行用紧凑标：蓝底「支」、微信双气泡、Visa 字标、Mastercard、带边框的 Apple Pay、绿底「$」。开了 Stripe 时这六个都出现；只开支付宝或微信时只显示对应的标。USDT 栏放 BNB、Arbitrum、Ethereum、Solana、TRON、Base 网络标，不放 Infini，也不放欧易。
- 确认框里选择支付方式与确认付款分开。切换方式后先更新币种、应付、手续费和到账预览，再由用户点独立确认按钮下单。
- 下单使用用户刚确认的同一支付方式；确认框打开或提交期间不会自动改选。
- 未选中可用方式时不能提交；提交中锁定选择并忽略重复确认。
- 档位售价按支付币种精度展示，不能把 `10.49` 收成整数 `10`。
- 未再使用的 `AmountInput.vue` 保持上游原样式，避免无引用的样式分叉。
- 支付渠道、回调验签、兑现、幂等和退款核心流程不重写。

**测试**

- 后端：`recharge_packages_test.go` 覆盖倍率 + 赠送、以及「另一档有赠送时零赠送档仍走倍率」。
- 后端：`payment_order_credit_snapshot_test.go` 走配置服务写入倍率 0.14 / 档位 200+赠送 5 → 真实 `PaymentService.CreateOrder`（EasyPay popup + 离线 load balancer，无真实付费）→ 订单 `Amount=33`、`PayAmount=200` → 改配置后再成功回调仍到账 33，重复回调不加余额，实付不符不到账。
- 后端：`payment_fulfillment_test.go` 的 `TestBonusPackageNotificationCreditsOrderSnapshotAndIgnoresReplay` 只覆盖「已落库订单行 + 回调履约」，不代替上面的 CreateOrder 链路。
- 前端 CI 白名单（根 `Makefile` 的 `FRONTEND_CRITICAL_VITEST`）登记 `rechargePackages`、`RechargeCheckoutDialog`、`RechargeCreditLine`、`RechargePackageSettingsEditor`、`RechargePackageGrid`、`currency` 与既有 `PaymentView`。PaymentView 覆盖支付宝 CNY 切到 Stripe USD 先改预览再确认，以及不可用方式 / 重复确认。

---

## 17. 模型广场侧栏与分类目录（2026-09-09）

登录用户通过侧栏「模型广场」进入 `/model-plaza`，按平台分类、后台分组名称选择
展示目录；匿名用户继续使用原公开页面。复用上游模型广场 API、开关与可见性裁剪，
新增空的启用分组展示，不公开账号或成本信息。v0.2.4 的有效订阅分组可见性修复采用上游实现。

2026-10-21 起，目录展示改为 `$1 = ¥1`：官方价不再乘 7，分组价 = 官方价 × 分组倍率。
规则条只写 `$1 = ¥1` 和这条公式，不再附「1 美元 = 1 元」括号，也不再写 `÷ 7`。
0.8 倍显示为 8 折，1 倍显示为 10 折。节省比例按这一对人民币价计算，只用于输入价。
低于 1 分的价格显示时只保留一位有效数字，但划线价与节省比例一律用未取整的价格比较（2026-11-26 起），
节省不足 1% 时不显示节省徽章。
该页主表是基础档展示价，不作为扣费依据；长上下文阶梯和分时时段不在主表铺开，
自 2026-11-25 起可逐模型展开查看（见下）。页面固定提示实际扣费以后台计费规则为准。后端实际计费及 Studio 售价接口不受影响。
图片模型按分组或渠道的 1K/2K/4K 档展示，单位「/ 张」，不再拆进输入/输出列。
视频模型按分辨率档展示，单位「/ 秒」。按次模型仍用「/ 次」。
官方价模式里，图片、视频、按次没有同单位官方价时显示 `-`。
说明中的 token 示例分别取本分组基础价与官方参考价，避免混用来源。

分类标签：智谱显示为 Zhipu，综合显示为 Image/Video 并固定排在最后，minimax 显示为 Minimax。
组内模型按 id 中的版本号从新到旧排列，同版本再按名称。渠道定价列表本身的录入顺序不改。

2026-11-25 起登录后目录的版式与信息：

- **版式**：价格列表标题、分组卡片、分组介绍和当前分组价表收在同一张卡片里；分组卡片按
  内容宽度排成一行，折扣徽章紧跟分组名，窄屏占满整行。价表模型名不换行，表格横向滚动。
- **字体与配色**：数字、货币符号和拉丁字符使用 Plus Jakarta Sans，中文沿用站点系统
  字体栈。该字体最初只在目录范围内加载，2026-11-26 起改为全站使用（第 21 节），目录
  组件不再单独引入。强调色使用站点主题的 `primary` 色阶（浅阶黄、深阶藏青），与全站的
  按钮、徽章、选中态一致：选中的分组卡片与价格模式切换为藏青，折扣徽章、分组介绍条与
  展开按钮为浅黄底，价格浅色模式下为藏青、深色模式下为黄；节省比例仍用绿色。2026-11-25
  的版本曾短暂使用橙色系，与站点主题不一致，次日改回主题色，并收口了暗黑模式下的半透底/
  边框分离度（改用 `primary-300`/`400` 透明阶替代偏暗的 `primary-900`/`800`）、平台分类
  Tab 的明暗 `color-mix` 对比度，以及官方参考价/单位/倍率说明的次级字色（`text-gray-500
  dark:text-dark-400`）与卡片倍率等宽数字。
- **分组计费信息标签**：分组介绍下列出专属分组、订阅、专属倍率（并标默认倍率）、
  高峰时段与倍率、图片/视频独立倍率（仅当组内有对应计费方式的模型）、未启用长上下文
  阶梯。分组启用高峰倍率时，每个 token 价格下加一行高峰价；按张、按次价格不叠加高峰
  因子，与后端计费一致。
- **逐模型展开**：有两档及以上长上下文阶梯或配置了分时倍率的模型，模型名旁出现
  「阶梯价 N 档 / 分时价 N 段」按钮，展开后逐档列出输入、输出、缓存创建、缓存读取四列
  及计价说明。官方价模式下列官方阶梯，不列分时。分组与官方档数不一致时官方参考留空。
- **其它**：1 小时缓存写入价与默认写入价不同时在缓存创建列单列一行；分组价低于官方价
  时官方价加删除线；组内没有任何模型低于官方价时隐藏对比列；不足 1 分的非零金额保留
  首位有效数字（`¥0.004`），不再显示成 `¥0.00`；复制模型名走站点统一的剪贴板提示。
- 目录形态不再在价表上方重复渲染分组徽章与描述（此前分组无高峰说明时会重复）。

这些都是展示层改动，价格数据仍取自与扣费同源的计价解析结果，后端接口未改。
未登录的独立页沿用上游 `PlazaModelPricingTable.vue`，本分支只保留排序与视频单位两处差异。

侵入点为 `AppSidebar.vue`、`AppHeader.vue`、`ModelPlazaView.vue`、原模型广场组件与
`model_plaza_service.go` 的空分组过滤；主要目录及价表放在新增的 `PlazaCatalog.vue`、
`PlazaPriceSheet.vue`、`plazaCatalog.ts`。没有修改实际扣费、余额或支付回调。
`ModelPlazaContent.spec.ts`、`PlazaPriceSheet.spec.ts`、`plazaCatalog.spec.ts` 已加入根
Makefile 的 CI 白名单，覆盖分类切换、保留展示价格、隐藏不兼容单位对比及说明常驻。
本机不运行构建/测试，最终验证由 GitHub Actions 执行。

---

## 18. Infini USDT / 稳定币托管收银台（2026-09-12）

按 [Infini Hosted Checkout](https://developer.infini.money/docs/en/3-checkout-mode) 新增 `infini` 支付通道，出现在充值确认框的 USDT 栏，样式与 Stripe / Infini 参考图一致：先选 RMB/USDT，再点「INFINI Stablecoin Payment」。

**接入方式**

- 后台「支付设置」启用 `infini`，再建 Infini 实例：Key ID、私钥（V2）或 Secret Key（旧版 HMAC，二者至少一项）、Webhook Secret、API Base（生产 `https://openapi.infini.money` / 沙箱 `https://openapi-sandbox.infini.money`）、法币币种（默认 USD）。
- 实例配置了私钥时下单走 `POST /v2/acquiring/order`，按下文「认证」用 Ed25519 签名；只配了 Secret Key 时走旧版 `POST /v1/acquiring/order`，用 HMAC-SHA256 签 `keyId + METHOD path + date`；`client_reference` 是本站 `out_trade_no`。响应兼容官方扁平字段和 `{code,data}` 包一层；只有 `order_id` 时会再调 `/v1/acquiring/token/reissue` 取收银台。HTTP 200 的业务错误（`code/message/detail`）按失败处理，不再报成「missing order_id or checkout_url」。
- 默认 `pay_methods=1`（链上加密/USDT）。Webhook：`POST /api/v1/payment/webhook/infini`，按 `timestamp.event_id.raw_body` 做 HMAC-SHA256 hex 验签（5 分钟时间窗，原始 body，禁止重序列化）。`event_id` 持久化去重。
- Infini 官方 `order.late_payment` 的 `status` 仍是 `expired`，以 `amount_confirmed` 为准。足额到账（含下方稳定币折算尾差范围内）必须履约；不足额/超容差多付/缺金额/币种不符拒绝履约并写审计。`order.expired` 仅在存在 `amount_confirmed` 时作为迟到账候选，禁止用应付 `amount` 冒充已付。
- 下单写入 schema_version=3 金额快照（套餐/到账/实付/手续费/汇率/币种/通道/实例）。因 Infini 将 USD 订单换算为链上稳定币并在入账后折回 USD `amount_confirmed` 时常出现 1 美分左右的汇率/精度舍入尾差，Infini 履约校验（Webhook 与主动查单统一经 `confirmPayment` → `infiniPaymentAmountsMatch`）允许有界最小货币单位容差：`expectedMinor / 500`（`0.2%`），下限 `2` 美分（`$0.02`）、上限 `50` 美分（`$0.50`），且不超过应付金额的 `10%`（防止极小额订单穿透），同时兼容上游返回超过两位小数的折算字符串先四舍五入到美分再比对。容差内履约仍按快照 `pay_amount` 与 `credit_amount` 入账，并在存在尾差时向 `ORDER_PAID`（及过期恢复的 `ORDER_RECOVERED`）审计日志追加 `confirmedAmount` 与 `expectedAmount` 供财务核对；非 Infini 法币通道继续调用 `paymentAmountsMatch` 做最小货币单位严格相等比对，配置变更不影响旧单。
- 余额套餐仍按人民币数字定价。到账公式不变：`round(套餐 × 余额充值倍率 + 赠送, 2)`。支付宝/Stripe 不换算，也不要用全局倍率去“充当” USDT 汇率。
- Infini/USDT 实付用独立设置 `USDT_USD_TO_CNY_RATE`（后台「USDT 余额换算汇率」）：`round(套餐 / 汇率, 2) + ceil(手续费)`。0 时回退 `SUBSCRIPTION_USD_TO_CNY_RATE`，方便存量只配了订阅汇率的站点。订阅 CNY 仍只看订阅汇率：`round(price × 汇率, 2)`。负数/NaN/Inf/超范围拒绝下单。
- Infini 下单法币只允许 USD。`InfiniSettlementCurrency` 固定返回 USD，不会返回 USDT。实例币种填了 CNY/USDT/空/其它码时，QuoteOrder 和 CreateOrder 走同一套 `resolveOrderSettlementCurrency`，quote/checkout-info/快照/CreatePayment 一律 USD，并仍按套餐 ÷ 汇率换算。Infini 报 `40016 Unsupported order currency` 就是把 CNY 传上去了。
- Infini 上游下单失败返回 `PAYMENT_PROVIDER_CREATE_FAILED`（检查密钥与环境），不再伪装成「支付方式不可用」。未配置实例返回 `PAYMENT_METHOD_NOT_CONFIGURED`。失败订单写入 `failed_reason`。
- 前端充值实付金额只展示 `POST /payment/quote` 的后端结果，下单只传套餐 `amount` + `payment_type`。Infini 无商户退款 API。

**认证（2026-11-25 起支持 V2）**

Infini 宣布收单 API 的 HMAC（v1）认证于 2026-11-30 停用，改用商户自持密钥的 Ed25519（V2）。
Webhook 验签是独立协议，未变。

- 商户本地生成 Ed25519 密钥对（`openssl genpkey -algorithm ED25519`），公钥上传到 Infini
  商户后台并勾选 `order.create`、`order.query`，得到 32 位 Key ID；私钥（未加密的 PKCS#8
  PEM）填入实例的「私钥」字段。V1 与 V2 的 Key ID 不通用。
- 实例有私钥即走 V2：`/v2/acquiring/order`（创建、查询）与
  `/v2/acquiring/order/token/reissue`。请求头为 `X-API-Key-ID`、`X-API-Timestamp`、
  `X-API-Nonce`（16 字节随机数的 base64url）、`Digest`（对实际发送的 body 字节取
  SHA-256，空 body 也要）和 `Authorization: Ed25519 signature="..."`；签名串为七行
  （`INFINI-OPENAPI-V2`、Key ID、方法、带查询串的路径、时间戳、nonce、Digest），LF 分隔
  并以 LF 结尾。被签名的路径取自实际请求 URL，保证与线上发出的逐字节一致。
- 只有 Secret Key 的实例继续走 v1，便于先发版、后切凭据。两种凭据都没有时拒绝保存。
- 私钥解析容忍表单把换行变成空格或字面 `\n`，也接受不带头尾的 base64；公钥、带口令的
  私钥、非 Ed25519 密钥会被拒绝，报错不回显密钥内容。
- V2 查询订单的实际返回是 `{code,message,data}` 包裹，订单金额与币种字段为
  `order_amount`、`order_currency`，已确认金额仍是 `amount_confirmed`；代码同时兼容
  官方指南里的扁平 `amount`、`currency`。到账判定仍只认 `amount_confirmed`。
- `privateKey` 按密钥字段处理（管理端 GET 脱敏、有在途订单时禁止修改）。
- 订单状态查询与 Webhook 使用进程内的服务商注册表，只在管理端保存支付配置或进程重启时
  重新加载；绕过管理端直接改库后，需在管理端保存一次该实例。

**关键文件**

```text
backend/internal/payment/provider/infini.go
backend/internal/payment/provider/factory.go
backend/internal/handler/payment_webhook_handler.go
backend/internal/service/payment_amount_match.go
backend/internal/service/payment_fulfillment.go
frontend/src/components/payment/providerConfig.ts
frontend/src/components/payment/RechargeCheckoutDialog.vue
```

**测试**

- 后端：`infini_test.go` 覆盖 v1 与 V2 签名（V2 以公钥验签并逐行比对签名串）、私钥解析与拒绝场景、V2 路径与空 body 摘要、两种查询返回形状、late_payment、过期查询、重放/篡改；`payment_amount_match_test.go` 与 `payment_fulfillment_test.go` 覆盖 Infini 分位舍入尾差放行与审计记录、超容差少付/多付拒绝、非 Infini 法币通道 1 美分偏差继续拒绝、重复 event_id、并发回调与快照不一致。
- 前端：确认框展示后端 quote 的实付/到账/汇率；下单仍只传套餐金额。

## 19. 首输出异常保护与 Telegram 通知（2026-10-31）

复用账号已有的「临时不可调度」，达到条件后暂停该账号参与新请求调度，到期恢复。
保护按账号统计，不是按渠道汇总，也不把账号改成永久禁用。

**入口与参数**

管理后台账号的新增、编辑、批量编辑弹窗，在「临时不可调度」中启用首输出保护。
账号 `credentials` 必须同时启用 `temp_unschedulable_enabled` 和
`temp_unschedulable_first_output_enabled`；未启用时不生效。

| 输入项 | credentials 字段 | 默认值 | 可填范围 |
|---|---|---|---|
| 首输出超时阈值 | `temp_unschedulable_first_output_limit_seconds` | 30 秒 | 1–3600 整数秒 |
| 临时不可调度时长 | `temp_unschedulable_first_output_cooldown_minutes` | 5 分钟 | 1–1440 整数分钟 |
| 统计时间窗口 | `temp_unschedulable_first_output_window_minutes` | 10 分钟 | 1–1440 整数分钟 |

触发次数固定为 **3 次**。旧账号缺少时间字段时沿用默认值；新提交的非法字段由服务端
拒绝，历史异常值读取时回退默认。新增、更新、批量更新、复制与导入复用参数校验。
仅关闭首输出保护会保留填写的时间值；关闭整个临时不可调度配置时清除对应配置字段。

**计时与计数规则**

- 用户所称的“首字节”在此指首个**有意义的流式模型输出事件**，包括文本、思考、
  拒答和有效工具调用；角色元数据、keepalive、空事件和纯 usage 不算首输出。
- 从实际上游发送开始观察；首输出未到且等待超过阈值也会计慢样本，不必等流结束。
  观察接在已接入的 OpenAI / Anthropic / Gemini 兼容转发路径；非流式与图像生成
  intent 不参与，不能把这项能力描述成所有 HTTP、媒体和 Realtime 请求的通用监控。
- 超过阈值累计一次；低于阈值清除计数和窗口；恰好等于阈值不累计也不清零。
- Redis 窗口从首次慢样本开始固定计时，后续慢样本不延长窗口；窗口过期重新统计。
  同一请求同一账号的慢重试只累计一次，快重试仍可清零。
- 达到 3 次后写入既有临时不可调度状态，记录触发时阈值、次数、窗口、暂停时长和
  恢复时间。低于阈值只清统计，不提前解除已经生效的暂停。

**修改配置与恢复**

参数修改对后续请求生效，已暂停账号保持原恢复时间。有效参数或保护启用状态变化会
更新 `extra.first_output_recovery_generation`，新统计与旧请求隔离；A→B→A 也不会
复活旧计数。仅修改账号名、缺省值改为显式默认值不会重置统计。
手动清除临时不可调度同时更换恢复代次，旧在途请求不能再次写回暂停。
自动恢复或成功的账号连通性测试保留首输出冷却，避免保护被测试结果提前解除。

**Telegram 通知**

在 `系统设置 → 网关` 的 Telegram 通知配置中启用，填写 Bot Token 和 Chat ID。
使用 `GET/PUT /api/v1/admin/settings/telegram-notification`，保存在既有 settings
的 `telegram_notification` 项，Bot Token 加密存储。本通知发送账号首输出触发的
暂停告警，不代表所有邮件事件都已接入 Telegram。
暂停成功后异步发送账号、平台、模型、实际阈值、窗口、次数、暂停时长及恢复时间；
通知失败不阻塞响应。账号停调详情与通知都读取触发时快照，旧记录兼容默认值。

**关键文件与合并注意**

- `backend/internal/service/first_output_config.go`、`first_output_protection.go`：
  参数校验、观察器、计数与条件写入；`telegram_notification.go`：通知设置和发送。
- `backend/internal/repository/first_output_protection_cache.go`：Redis 原子计数及领取；
  `account_repo_first_output.go`、`account_repo.go`：配置比较、恢复代次及数据库条件更新。
- `backend/internal/repository/http_upstream.go`、各协议流式转发：必须保留实际发送时
  开始计时与有效输出事件回调；不能用任意 SSE 帧替代有效输出，也不能把本地排队计入。
- `backend/internal/service/ratelimit_service.go`、账号管理服务和 Wire 装配：保留手动
  恢复隔离、测试恢复保护、配置校验和通知注入，不能只保留前端开关。
- `frontend/src/components/account/FirstOutputProtectionFields.vue`、
  `firstOutputProtection.ts`、三个账号弹窗及 `TempUnschedStatusModal.vue`：共同维护
  新增/回填/批量保存/重置/详情展示；中英文文案随实际参数变化。
- `frontend/src/components/admin/settings/TelegramNotificationSettings.vue`、
  `SettingsView.vue` 及管理端设置路由：保留独立的 TG 设置入口和令牌保护。

无需新表、Ent schema 或数据库迁移；复用账号 credentials / extra JSON、既有暂停
字段、settings 和 Redis。上游改动账号保存或恢复逻辑时，必须保留条件写入及代次
语义，防止已关闭保护、已恢复账号被旧请求再次暂停。

**回归测试**

后端：`service/first_output_config_test.go`、`first_output_protection_test.go`、
`first_output_protection_regression_test.go`、`telegram_notification_test.go`；
`repository/first_output_protection_cache_test.go`、`first_output_forwarding_test.go`、
`account_repo_first_output_integration_test.go` 及账号仓储测试。
前端：共享字段、创建/编辑/批量编辑、停调详情和 TG 配置的组件测试。
重点覆盖自定义时间、低于/等于边界、重试去重、计时起点、并发触发、手动恢复、
A→B→A、默认兼容、非法输入和批量更新。已发布提交的验证证据见合并记录。

---

## 20. OpenAI API Key 账号同步请求开关（2026-11-26）

部分中转上游拒绝非流式请求：同一请求改成流式即可成功，同步发出则直接返回 HTTP 400。
已见到的返回有只含一句「请求被拒绝」的 400，也有错误码 `stream_required`。前者与客户
真正发错请求时的 400 无法区分，网关不会据此换号，于是落到这类账号上的同步请求全部失败。
因此不靠报错识别，由管理员在账号上声明。

**入口与存储**

管理后台 OpenAI 平台、API Key 类型账号的新增与编辑弹窗：「允许同步（非流式）请求」，
默认勾选。取消勾选时写入 `extra.openai_sync_upstream_disabled = true`；勾选时删除该键，
所以存量账号无需迁移，行为不变。批量编辑弹窗未提供该项。OAuth 账号的上游请求始终是
流式，不显示该项。

**调度规则**

| 请求 | 开关关闭的账号 |
|---|---|
| 所有流式请求 | 照常调度 |
| 非流式 `/v1/chat/completions`、`/v1/messages` | 照常调度（网关本就以流式请求上游再聚合返回） |
| 非流式 `/v1/responses` | 跳过，改派同分组其它账号 |
| `/v1/alpha/search`（没有流式形态） | 跳过，改派同分组其它账号 |

- 判定只针对网关会以同步方式转给上游的请求：handler 在选号前用
  `WithOpenAISyncUpstreamRequest` 标记请求上下文，选号时由
  `openAISyncUpstreamVetoReason` 否决不接受同步的账号，否决原因为 `sync_upstream_disabled`。
- 否决点紧挨已有的生图尺寸否决，共三处：旧调度引擎的统一资格判定
  （`openai_gateway_scheduling.go`）、高级调度器的候选检查（`openai_account_scheduler.go`）、
  `previous_response_id` 复用路径（`openai_ws_forwarder_support.go`，跳过复用但保留绑定，
  同一响应链上的流式请求仍粘连原账号）。
- 会话已粘在开关关闭的账号上时，同步请求改派到其它账号，会话随之改绑过去，之后该会话的
  流式与同步请求都落在新账号上。
- 同分组所有账号都关闭开关时，同步请求返回无可用账号。
- 该键必须进调度快照投影（`repository/scheduler_cache.go` 的 `filterSchedulerExtra`）：
  候选过滤读的是投影，裁掉后开关形同未设置。
- 开关须经管理端保存才会刷新调度缓存；直接改库不会立即生效。

**关键文件**

```text
backend/internal/service/openai_sync_upstream.go
backend/internal/service/openai_gateway_scheduling.go
backend/internal/service/openai_account_scheduler.go
backend/internal/service/openai_ws_forwarder_support.go
backend/internal/repository/scheduler_cache.go
backend/internal/handler/openai_gateway_handler.go
backend/internal/handler/openai_alpha_search.go
frontend/src/components/account/CreateAccountModal.vue
frontend/src/components/account/EditAccountModal.vue
```

**回归测试**

后端：`service/openai_sync_upstream_test.go` 在高级调度、旧引擎批量负载、旧引擎顺序三种
模式下覆盖同步请求换号、流式请求不受影响、全部关闭时失败及粘性会话改绑；
`repository/scheduler_cache_unit_test.go` 覆盖快照投影保留该键。
前端：`CreateAccountModal.spec.ts`、`EditAccountModal.spec.ts` 覆盖默认不写键、取消勾选
写入、重新勾选删除，以及仅在 OpenAI API Key 账号显示。

**合并注意**

上游若重构 OpenAI 选号的候选检查或 `previous_response_id` 复用路径，需保留这三处否决；
上游若新增会以同步方式转给上游的 OpenAI 入口，需在其 handler 选号前补上标记。

---

## 21. 全站字体与主题对比度收口（2026-11-26）

全站的数字、货币符号和拉丁字符使用 Plus Jakarta Sans（`@fontsource-variable/plus-jakarta-sans`，
可变字重 200–800，OFL），等宽代码、API Key 与终端使用 JetBrains Mono
（`@fontsource-variable/jetbrains-mono`，可变字重 100–800，OFL）。两套字体均不含中日韩字符
（也不含全角 `￥`），中文由浏览器回落到原有的系统字体栈，中文观感不变。

- `frontend/src/styles/fonts.css` 仅声明两套字体的 `latin` 子集 `@font-face`（分别约 27 KB、
  40 KB，`font-display: swap`），避免把西里尔/希腊/越南语等无关子集打进 Go 嵌入产物；
  `frontend/src/main.ts` 在 `style.css` 之前引入。字体与站点同源，现有 CSP `font-src 'self'` 已覆盖。
- `frontend/vite.config.ts` 新增 `preloadPrimaryFont()` 构建插件，自动向产物 `index.html` 注入
  带 `crossorigin` 的 `<link rel="preload" as="font" type="font/woff2">` 预加载主字体，降低首访闪烁。
- `frontend/tailwind.config.js` 的 `fontFamily.sans` / `fontFamily.mono` 分别将两套可变字体置于首位，
  并将 `primary-400` 由 `#4e78d6` 提亮至 `#6c94ec`（暗黑下徽章、侧栏激活态对比度达 WCAG AA）；
  `frontend/src/styles/onboarding.css` 改为继承全局字体并在快捷键徽章首位加上 `JetBrains Mono Variable`。
- `frontend/src/style.css` 对 `table` 统一设置 `font-variant-numeric: tabular-nums`：Plus Jakarta Sans
  的数字默认不等宽（`1` 的字宽约为 `0` 的一半），不处理的话用量、账单等表格里的数字无法纵向对齐；
  标题和卡片上的数字保持默认字形，表格之外需要对齐数字的地方继续用 `tabular-nums`。
- 同步修复三处主题残留：`HomeView.vue` 与 `AuthLayout.vue` 背景网格由上游青绿改为藏青系淡网格，
  `HomeView.vue` 暗色终端 `.code-url` 改为 `#7aa2f7`，`OpsSwitchRateTrendChart.vue` 暗黑折线切为 `#6c94ec`。

**合并注意**：`main.ts`、`tailwind.config.js`、`style.css`、`vite.config.ts` 均为上游文件。上游若调整
字体栈、构建插件或入口样式顺序，保留 `fonts.css` 在 `style.css` 之前、两套字体位于栈首位以及
`preloadPrimaryFont()` 插件即可；`pnpm-lock.yaml` 更新时需保持与 Dockerfile `pnpm@9`（含 `libc` 字段）兼容。

---

## 22. 官网价格与状态对接（2026-11-27）

官网（`www.pigcode.ai`，独立的静态站仓库）和本站各展示一份价格与状态会出现两套口径，所以统一为
**官网维护一份页面，本站内嵌**，数据仍由本站提供。三个部分互相独立：

**1. 模型广场内嵌官网价格页。** `ModelPlazaView.vue` 不再自己取数渲染，而是 iframe 内嵌
`https://www.pigcode.ai/pricing.html?embed=1`。官网价格页的数据来自本站匿名的
`GET /api/v1/model-plaza`（由官网的反向代理转发）。代价：登录用户在广场里看不到自己的专属分组与
专属倍率，只有公开价格。CSP 的 `frame-src` 强制包含官网域名（`security_headers.go` 的
`requiredCSPDirectiveValues`），后台自定义 CSP 也不会把它挤掉。
官网页面通过 `postMessage` 上报高度（`pigcode-pricing-height`），本页只接受来源为官网域名**且**发送方是本页 iframe 的消息
（2026-12-01 起，同源的其他窗口发来的忽略）。8 秒内没有握手：iframe 还没加载完时显示超时面板，但 **iframe 保留在页面里**，
慢网络下加载完成后自动显示；已加载但没有上报高度时，在上方显示重试与新窗口打开的提示条。测试见
`views/__tests__/ModelPlazaView.spec.ts`。

**2. 官网状态页的数据接口。** `GET /api/v1/internal/site/status`
（`handler/site_snapshot_handler.go`、`repository/site_status_repo.go`、`routes/site_snapshot.go`）。

- 直接统计 `usage_logs` 与 `ops_error_logs`，**不使用渠道监控**（v1 主动探测、v2 被动聚合都不用），
  后台切换或调整渠道监控不影响它。错误日志由运维监控写入，关掉那边的错误记录这里就看不到失败。
- 返回最近 24 小时、48 个已结束的半小时桶，只含非专属分组（与匿名模型广场同一套可见规则），
  只输出状态、可用率、首字延迟中位数，不输出任何请求数量。
- 判定阈值是 handler 顶部的常量：桶内请求 ≥ 20 时失败率 ≥ 20% 为故障、≥ 5% 为波动；5–19 个请求时
  最多报波动；少于 5 个按正常。失败只算服务侧的（`error_owner` 为 provider/platform、非业务限制、
  最终状态码 ≥ 500 或 429）。首字延迟只展示，不参与判定。
- 分组当前状态取最近 3 个桶里最新一个有真实流量的桶；都安静时回落到 24 小时合计，
  避免“请求很少但几乎全失败”的分组显示正常。
- 自带进程内缓存：一个半小时窗口内最多计算两次，并发请求共用一次计算，计算失败继续返回上一份。
  生产数据上一次计算约 1.5 秒。
- 两道开关：环境变量 `SITE_STATUS_ENABLED=true`（默认关闭，返回 404），且 TCP 对端必须是回环或私网地址
  （即只接受本机反向代理转来的请求）。不挂 JWT、不进审计。

**3. 「分组状态」页。** 用户侧边栏的独立菜单（`/group-status`，`views/user/GroupStatusView.vue`），
iframe 内嵌 `https://www.pigcode.ai/status.html?embed=1`，后台与官网看到同一份状态。

- 由后台设置「分组状态」开关控制（`group_status_enabled`，默认关闭），与上游的「渠道监控」开关
  **相互独立**：可以只开其中一个，随时切换。想恢复上游自带的渠道状态页，关掉这一项、打开渠道监控即可。
- 内嵌逻辑在 `components/common/SiteEmbedFrame.vue`：只向官网传 `theme` 和 `lang`，
  **不传用户 ID 和登录令牌**。这也是没有用后台「自定义菜单」来做的原因——自定义菜单的三种打开方式
  都会把 `user_id` 和 `token` 拼进目标地址，那是给 Studio 免登录用的，不适合公开页面。
- 官网页面通过 `postMessage` 上报内容高度（`pigcode-status-height`），本页据此调整 iframe 高度，
  并把主题、语言切换同步过去（`pigcode-embed-sync`）。8 秒内没有握手则显示重试与新窗口打开。
- 这个开关只管本站的菜单，不影响官网状态页（那边由第 2 点的环境变量控制）。

模型广场的内嵌暂时没有改用 `SiteEmbedFrame`，逻辑是同一套，后续可以合并。

---

## 23. MCP 授权申请写权限（2026-11-30）

上游提供 OAuth 认证的管理 MCP（上游 PR #8389，2026-10-30 合并），授权确认页始终默认「只读」，
OAuth 也只有一个 `mcp` scope。客户端需要写类工具（如创建、管理个人 API Key）时，无法在授权请求里
表达这一意图，用户不手动改下拉框就会得到只读授权。本分支（PR #21）增加 `mcp:write` scope：

- **发现元数据**：`/.well-known/oauth-protected-resource*` 与 `/.well-known/oauth-authorization-server`
  的 `scopes_supported` 改为 `["mcp", "mcp:write"]`（`handler/mcp_oauth_handler.go`）。
  `WWW-Authenticate` 仍为 `scope="mcp"`，不变。
- **授权校验**（`service/mcp_oauth_service.go`，常量 `MCPOAuthWriteScope`）：`scope` 接受空、`mcp`、
  `mcp:write`，以及由这两者组成、以空格分隔、顺序不限的列表（如 `mcp mcp:write`，含 `mcp:write` 即视为申请写权限；
  2026-12-01 起）。未知值或重复的 scope 返回 `invalid_scope`。MCP 官方 SDK 在没有 `WWW-Authenticate` 质询时（例如在
  Claude Code 里用 `/mcp` 手动认证）会申请资源元数据 `scopes_supported` 里的全部 scope，只接受单个值会让授权页直接报
  「授权请求无效」。授权页的 `requestedOAuthScope` 与后端 `normalizeMCPOAuthScope` 规则一致。`GET /api/v1/user/mcp/authorize` 预览返回规范化后的
  请求 scope。
- **最终权限仍由用户决定**：`Decide` 只看用户提交的 `read_only`。`POST /api/v1/mcp/oauth/token` 返回
  实际授予的 scope（`read_only=false` 为 `mcp:write`，否则为 `mcp`）；对只读授权用 `scope=mcp:write`
  刷新令牌会被拒绝（RFC 6749 §6，禁止刷新时扩大权限）。
- **授权页**（`views/auth/MCPOAuthAuthorizeView.vue`、`api/mcp.ts`）：请求 `mcp:write` 时显示写权限提示
  （授权后应用可创建和管理 API Key），默认值按回调地址区分：
  - 回调到本机回环地址（`localhost`、`127.0.0.1`、`[::1]`，按浏览器解析后的主机名判断）的客户端，
    默认选中「允许修改」，提示为 `mcp.requestedWriteHint`；
  - 回调到其它地址的客户端一律默认「只读」，提示改为 `mcp.requestedWriteHintReadOnlyDefault`，由用户
    自己决定是否改为「允许修改」。客户端注册是匿名的，外部回调的授权链接可能来自任何人，默认只读可避免
    用户不细看就把可创建 API Key 的权限交给对方。
  - 用户把访问范围切到「管理员」时，操作权限重置为「只读」，管理员写权限必须在切换后单独再选。
  - 最终授予的权限始终以用户提交的选择为准；不带 scope 或带 `scope=mcp` 的老客户端行为不变（默认只读、
    不显示写权限提示）。
- 无数据库迁移、无设置项。测试：`mcp_oauth_service_test.go`、`handler/mcp_oauth_handler_test.go`、
  `server/routes/mcp_oauth_test.go`、`views/auth/__tests__/MCPOAuthAuthorizeView.spec.ts`。

**后台开关（2026-11-30）**：上游只用部署配置 `MCP_PUBLIC_URL` 决定 MCP 开关，改动要改环境变量并重建容器。本分支增加
系统设置 `mcp_access_enabled`（「功能」页「MCP 接入」卡片，默认关闭），MCP 在**部署地址已配置且开关打开**时才开放：

- 公开设置的 `mcp_enabled`（侧栏「MCP 接入」菜单）取两者同时成立；`SettingService.MCPAccessEnabled` 读取已缓存的
  公开设置（保存设置时立即失效），不额外查库。
- `MCPOAuthHandler.ResourceURL` 在开关关闭时报错，于是 MCP 传输接口、OAuth 发现、注册、换令牌、撤销以及用户侧
  授权页接口全部返回 503；已签发的令牌也无法使用，重新打开后恢复。切换立即生效，无需重启。
- 后台设置接口另返回只读的 `mcp_configured`（部署是否设置了 `MCP_PUBLIC_URL`），未配置时设置卡片提示开关不会生效。
- 部署：生产 compose 默认不传 `MCP_PUBLIC_URL`，需在 `environment` 中加 `MCP_PUBLIC_URL=${MCP_PUBLIC_URL:-}` 并在 `.env`
  填站点根路径下的 `https://<域名>/api/v1/mcp`。前置 CDN/WAF 若对 `/api/` 做认证拦截，需放行 `/api/v1/mcp` 与
  `/api/v1/mcp/oauth/{register,token,revoke}` 四个精确路径；`/.well-known/oauth-*` 发现端点也必须可达。
- 开关关闭时 OAuth 撤销接口仍返回 200（上游实现，RFC 7009 对未知令牌同样返回 200），MCP 传输接口返回的提示沿用上游的
  `MCP_OAUTH_NOT_CONFIGURED`，不区分「未配置地址」与「后台关闭」。
- 改动沿用「分组状态」开关的设置链路（`domain_constants`、`setting_parse`、`setting_update`、`setting_public`、
  `settings_view`、DTO、管理端读写与审计），测试见 `handler/mcp_oauth_handler_test.go` 的
  `TestMCPOAuthHandlerAdminSwitchClosesMCP`、`setting_service_public_test.go` 与 `SettingsView.spec.ts`。

**合并注意**：上述文件均为上游文件，本地是在其中追加分支逻辑。v0.2.26 合并时，上游 PR #9027 把授权页的
原生 `<select>` 换成公共 `Select` 组件，与本地改动冲突；处理方式是采用上游 `Select`，再把本地的
`aria-describedby` 条件与 `mcp-requested-write-hint` 提示加回。上游若自行支持写权限 scope，按长期合并
规则改用上游实现并删除本节。

## 媒体转存与异步图片对象存储的补充说明

上游 `docs/ASYNC_IMAGE_TASKS.md` 描述的是异步图片任务与 `image_storage`。本分支在其基础上增加了**独立的媒体对象存储**（视频 + TTS 音频），与图片存储互不影响：

- 要接入 S3 之外的图片厂商，实现 `service.ImageStorage`（`Save(ctx, key, contentType, data) (url, error)`）即可；**视频转存另需实现 `service.VideoObjectStorage`**（`UploadVideo`，接收 `io.Reader`；外加 `PresignVideo`），**音频归档需实现 `service.AudioObjectStorage`**（方法集与 `ImageStorage` 相同，故 `*S3ImageStorage` 天然满足）。
- 已完成的 Grok 视频使用独立的 `video_storage` 开关与 S3 目标，配置见本文件第 3 节。
- 音频触发时机：`/v1/tts` 上游返回 <400 时，响应写回客户端后异步归档；`/stt`、`custom-voices`、realtime 一律不归档。
- 视频触发时机：xAI 侧完成状态值为 `done` 或线上实际返回的 `completed`（且 `video.respect_moderation` 不为 `false`），第一次成功的 `GET /v1/videos/generations/{request_id}`（或 `/v1/videos/{request_id}`）状态轮询会把上游视频以分片方式流式写入 `<prefix>` 下，然后在完成 JSON 里补上新的 `video_url` 与 `url_expires_at`。内容接口在该记录存在时重定向到新签发的预签名 URL；上传失败则保持原有的状态与内容透传行为不变。
- 异步图片任务的平台支持范围本分支已扩展：除 OpenAI 与 Grok 外，**Gemini 分组以及已解析到 OpenAI/Grok/Gemini 的复合分组也可使用**（见本文件第 4、13 节）。上游文档中「Only OpenAI and Grok groups are supported」的表述对本分支不适用。

---

## 非功能性差异

以下差异不属于用户可见功能，但也在 diff 中：

- **文档**：二开文档只有 `docs/MERGE_RECORDS.md` 与 `docs/FORK_FEATURES.md`（本文件）两份。**所有上游文档保持与上游逐字一致，零本地改动**——原先加在 `DEV_GUIDE.md` 与 `docs/ASYNC_IMAGE_TASKS.md` 里的二开章节已于 2026-08-13 全部迁入本文件，以消除这两处合并冲突面。根目录曾有三份一次性产出的中文文档（Claude Code OAuth 独立网关规格、Cloudflare 防护方案与源码审计），同日删除，需要时从 git 历史取回，见 [MERGE_RECORDS.md](./MERGE_RECORDS.md) 对应条目。
- **订阅每日窗口测试残留**：`service/subscription_window_test.go`（本地新增）、`subscription_assign_idempotency_test.go`、`user_subscription_daily_quota_test.go` 的 stub 起点调整，以及 `subscription_service.go` 的一行注释翻译。**业务逻辑与上游完全一致**，属于历史二开被上游取代后剩下的测试侧残留，可在下次合并时考虑清理。
- **`frontend/package.json`**：`pnpm.overrides` 比上游多一条 `nanoid@<3.3.18` 安全下限约束。不影响功能，但会让 `pnpm-lock.yaml` 与上游长期不同。
- **根 `Makefile`**：`FRONTEND_CRITICAL_VITEST` 追加了 `backupObjectStorage.spec.ts`、充值档位相关的 payment 组件测试，`views/auth/__tests__/MCPOAuthAuthorizeView.spec.ts`（2026-11-30）与 `views/__tests__/ModelPlazaView.spec.ts`（2026-12-01）。CI 的 frontend job 只跑这个白名单，不登记等于用例不会被执行。
- **`paseo.json`**：内容为 `{}` 的工具占位文件。

## 上游合并冲突高发点

按侵入程度排序，合并上游时优先检查：

1. **装配文件**：`cmd/server/wire_gen.go`、`service/wire.go`、`repository/wire.go`、`handler/wire.go`、`server/routes/admin.go` —— 被 4 组功能反复修改。
2. **设置链路 7 文件**：`service/domain_constants.go`、`setting_parse.go`、`setting_update.go`、`settings_view.go`、`handler/dto/settings.go`、`handler/admin/setting_handler.go`、`setting_handler_update.go` —— 同时承载请求审计、请求拦截、自定义菜单打开方式（`dto/settings.go` 的 `CustomMenuItem.OpenMode` 与 `setting_handler_update.go` 的取值校验），以及「分组状态」`group_status_enabled` 与 MCP 后台开关 `mcp_access_enabled`（另有 `setting_public.go`、`setting_handler_audit.go` 与前端 `SettingsView.vue`）。上游新增设置字段时按字段逐个合并，并同步 `server/api_contract_test.go` 的后台设置快照，否则 CI 的契约测试会失败。
3. **网关热路径**：`gateway_handler.go`、`gateway_handler_chat_completions.go`、`gateway_handler_responses.go`、`openai_chat_completions.go`、`openai_gateway_handler.go` —— 审计埋点与拦截判断都插在这里。
4. **前端大文件**：`views/admin/SettingsView.vue`（+487 行，承载审计、拦截两组配置与自定义菜单打开方式下拉框）、`views/admin/BackupView.vue`（+145）、`views/admin/UsageView.vue`（+41）。
5. **Realtime 语音链路**（2026-08-19 引入）：`routes/gateway.go` 两处 `/realtime` 闭包（上游若改 grok 语音路由必撞，保住 openai 分支即可）；`service/account.go` 的能力 switch（上游新增能力时保留 `realtime` case，否则语音调度全量失效）；`usage_log_repo_insert/query.go` 列序（上游加列时维持「audio 四列在 `session_id` 与 `created_at` 之间」，守护测试 `usage_log_session_id_unit_test.go` 会拦）；`pkg/openai/constants.go` 与 `pkg/xai/models.go` 默认模型表（上游刷新模型清单时保留语音条目，否则候选与 `/v1/models` 同时回退消失）；`billing_service.go` 的 `computeTokenBreakdown`（上游改计费拆分时需保 audio 分支与回退语义）；前端 `AccountTestModal.vue`、`GroupsView.vue`、三个账号弹窗。
6. **导航与自定义页面**：`components/layout/AppSidebar.vue`（+65/-22）、`views/user/CustomPageView.vue`（+41）—— 自定义菜单打开方式引入。**这两个是上游高频改动的布局文件，且本地改动是「改写既有结构」而非「追加新块」**，冲突概率高于上面几处按块追加的改动：
   - `AppSidebar.vue`：三处 `router-link` 被改成 `<component :is="item.href ? 'a' : RouterLink">`。上游若重构侧边栏渲染或调整这几处链接属性，会直接冲突。合并时保留「外链项渲染成 `<a>`」这一语义即可，标记类名与 `data-tour` 等属性以上游为准。另注意 `NavItem` 接口新增了 `href`/`newTab` 两个可选字段，以及 `customMenuNavItem` / `navLinkProps` 两个本地函数。
   - `CustomPageView.vue`：新增 `externalUrl` 计算属性与 `followExternalTarget`，以及一个 `watch(externalUrl)`。该文件其余部分（Markdown 渲染、TOC、iframe 嵌入）均为上游实现，合并时应整体采用上游版本后再把这三块搬回。

7. **两侧各加一列/一项的并列结构**（2026-11 两次合并均命中）：
   - `repository/account_repo.go` 的 `lockAndMergeAccountProbeExtra`：上游与二开（首输出保护）都往同一条 `SELECT` 与 `rows.Scan` 追加列。合并时上游列在前、二开两列（`first_output_recovery_generation` 与配置变更判定）在最后，SQL 列顺序与 Scan 顺序必须一致，三个 sqlmock 仓储测试的列清单同步改。
   - `ent/` 生成代码：两侧各给同一张表加字段时，Git 能自动合并且能编译，但 `ent/runtime/runtime.go` 的字段下标会错位（v0.2.23 合并时 `groups` 表 15 个字段各错一位）。**凡涉及 `ent/schema` 的合并必须重新 `go generate ./ent` 并检查差异。**
   - `openai_gateway_usage.go`：上游把计费取数收进 `OpenAIUsage.billingUsageTokens()`，二开的三个音频 token 字段须留在该函数内，否则 Realtime 音频不再按音频单价计费。
   - `Account.ApplyHeaderOverrides` 等上游改签名的方法：二开独有的调用点（Realtime 代理、Realtime 账号测试、Grok 视频转存）不会出现文本冲突，只会编译失败，需逐处补参数。
   - `go.mod` 的 `github.com/google/subcommands`：`go mod tidy` 会删掉它，但 `cmd/server` 的 `go generate`（wire）需要它，保留。

8. **全局「纸·墨·金」主题令牌与覆写层**（2026-11-28 引入）：
   - `frontend/tailwind.config.js`：重定义了 `primary`（浅/深面中性暖石与深海灰蓝）、`gray.50-300`（仅浅阶暖化，`400-950` 保持 Tailwind 原冷灰）、`dark`（`#0a0f1a` / `#070b14` / `#101724` / `#1f2b40`）以及 `mesh-gradient: 'none'`、`shadow-glow` 去黄。上游若新增颜色或动画，合并时应保留上述色板与去黄设置。
   - `frontend/src/styles/theme-overrides.css`（由 `frontend/src/main.ts` 在 `style.css` 之后单独引入）：包含全站方案 B+ 交互覆写区（裸写 `bg-primary-500/600 text-white` 的主按钮、`from-primary-400/500 to-primary-600` 渐变按钮与头像/图标块、带/不带 `role="switch"` 的全部圆角胶囊开关、`peer-checked:` 复选框开关、暗色纯白主按钮内 `.text-white` / `.border-white` 加载转圈，以及步骤圆点/勾选圆点反色）。**必须保持独立文件并在 `style.css` 之后引入**，确保输出严格位于 Tailwind 变体类之后且不被 `style.css` 内的 `@apply` 克隆膨胀；合并上游改动 `main.ts` 时保留该 `import` 即可。
   - `frontend/src/components/common/DataTable.vue`：固定列（`.sticky-col` / `.sticky-header-cell`）背景与移动端卡片统一为 `#ffffff` / `#fafaf8`（浅色）与 `#101724` / `#162033`（深色），并去掉表头拉宽中文字符的 `uppercase tracking-wider`；另有少量用户前台视图（`AuthLayout.vue`、`AppHeader.vue`、`UserDashboardStats.vue`、`UserDashboardCharts.vue`、`RedeemView.vue`、`ProfileInfoCard.vue`、`ProfileAvatarCard.vue`、`RechargeCheckoutDialog.vue`）按同色板与移动端防挤压排版精修（刻意不触碰 `/admin/*` 高频合并区）。

9. **MCP OAuth 授权链路**（2026-11-30 引入，第 23 节）：`service/mcp_oauth_service.go`、
   `handler/mcp_oauth_handler.go`、`frontend/src/views/auth/MCPOAuthAuthorizeView.vue`、
   `frontend/src/api/mcp.ts` 与 `i18n/locales/{zh,en}/mcp.ts` 均为上游文件。上游改授权页或 scope 校验时
   保住三点即可：`scopes_supported` 含 `mcp:write`；令牌接口返回实际授予的 scope 并拒绝刷新时升权；
   授权页只对本机回环回调的 `mcp:write` 请求默认「允许修改」、外部回调默认只读，切到管理员范围时重置为只读；`ResourceURL` 保留后台开关 `mcp_access_enabled` 的判断，上游若改用其它方式决定 MCP 是否开启，需把该开关接到新入口。

10. **内容审计排除账户门**（2026-12-02，上游 #9191 的实现上保留 5 处审查修复）：
    `handler/content_moderation_account_gate.go` 的 `resetWSRetryAccountModeration` 与 `checkSelectedAccountModeration`、
    `service/content_moderation_input.go` 的 `collectSingleResponsesItem`、`service/content_moderation.go` 中
    `inflightSync.DoChan` 的闭包。上游重写这几处时保住四点即可：数组里的裸字符串项按用户文本提取；
    当前轮换号重放只在上一个账户属于排除名单时才重建待审上下文（已审过的轮次不重审）；重置时不清除
    `ops_account_id` 且经 `c.Set` 写上下文；审计出结论后释放请求体副本、singleflight 闭包内 recover。
    回归用例在 `content_moderation_account_gate_test.go`（`WSRetryAuditsRebuiltPayloadWithBareStringInput`、
    `WSRetryDoesNotReauditTurnAlreadyChecked`）与 `content_moderation_input_test.go`
    （`ResponsesBareStringItemExtracted`）。上游若自行修掉对应问题，直接采用上游实现并删除这里的差异。

11. **Grok 异步视频完成状态计费与转存兼容**（2026-12-03）：上游 `service/grok_media.go` 的
    `isOfficialGrokVideoStatusDone` 按文档仅接受 `"done"`，但 xAI 线上视频查询接口实际返回
    `"status":"completed"`，会导致计费与对象存储转存均不触发。本分支在 `IsGrokVideoStatusBillable`
    同时接受 `"done"` 与 `"completed"`（并拦截 `video.respect_moderation == false`），同步更新
    `grok_media_video_billing_test.go` 与 `grok_media_content_test.go`。上游若自行修复，直接采用上游实现。

**Go 版本升级必查 Dockerfile**：上游 v0.1.177 把 `backend/go.mod` 升到 1.26.6、四处 workflow 断言也同步改了，**但漏了三个 Dockerfile**（根 `Dockerfile`、`deploy/Dockerfile`、`backend/Dockerfile`），它们仍钉在 `golang:1.26.5-alpine`。官方 golang 镜像设了 `GOTOOLCHAIN=local`，容器里的 Go 低于 go.mod 要求时不会自动下载工具链，直接报 `go.mod requires go >= 1.26.6 (running go 1.26.5; GOTOOLCHAIN=local)`，镜像构建在 `go mod download` 一步失败。本分支已在 2026-08-15 修正为 1.26.6。
注意上游 `DEV_GUIDE.md` 的升级指引只列了 go.mod 与四处 workflow 断言，**没有提 Dockerfile**——这正是它自己翻车的原因。合并任何带 Go 版本变更的上游代码时，务必执行：

```bash
grep -rn "golang:1\.[0-9.]*-alpine" Dockerfile deploy/Dockerfile backend/Dockerfile
grep "^go " backend/go.mod
```

两者必须一致。

**文档不再是冲突点**：所有上游文档（`README*.md`、`CLA.md`、`DEV_GUIDE.md`、`docs/` 下 7 份）本地零改动，可在合并时直接采用上游版本，无需人工比对。二开说明一律写在本文件里。这条约束请在后续改动中保持——需要补充上游功能的二开行为时，写进本文件对应章节并在其中指明上游文档的哪一句不适用，而不是回头去改上游文档。

## 已由上游接管、不再维护的历史二开

再次遇到相关需求时应直接使用上游实现，不要恢复旧代码：

| 历史二开 | 接管时间 | 说明 |
|---|---|---|
| 按响应模型计费 | 2026-08-12 | 上游实现含确定性价格识别、冲突回退、零价保护、渠道价格边界与媒体用量保护，本地实现已完全移除，diff 中无残留 |
| 数据库备份与对象存储 | 2026-08-12 | 上游实现含大文件分卷上传、恢复与失败清理；当前 `backup_service.go` 的本地差异只是视频转存所需的 `RegisterS3ConfigInvalidator` 钩子 |
| 内容审计排除账户与热路径优化 | 2026-12-02 | 二开分支 `perf/content-moderation-hotpath`（`4074d3b37`、`a56ed6f9f`）与上游 #9191 是同一设计的两个版本。上游版含维护者审计修复（排除账户不再压制 image_safety / cyber_policy 的记录与封禁计数、超限多图不复用放行缓存、账户搜索按字符截断等）和后台 worker 的 `Stop`，二开版已整体回滚（`01151543a`）；仅在上游代码上保留 5 处审查修复，见「上游合并冲突高发点」第 10 项 |
| 订阅额度滚动窗口 | 上游自行实现 | 上游改为按自然日对齐的 `automaticDailyWindowStartAt`，生产代码与上游一致，仅剩测试侧残留 |

## 验证命令

```bash
# 后端
cd backend
go build ./...
go test -tags unit ./internal/service/ ./internal/handler/ ./internal/server/routes/ ./internal/repository/
go test ./...

# 前端
pnpm --dir frontend run build
pnpm --dir frontend exec vitest run src/views/admin/__tests__/BackupView.spec.ts

# Realtime 语音链路（后端）
cd backend
go test -tags unit ./internal/service/ ./internal/handler/ -run 'Realtime|Audio'
```

注意：本仓库约定**不在本机跑构建/测试**（机器性能受限），以上命令由 GitHub Actions 执行（push 触发 CI；`ent/schema` 变更走 `.github/workflows/entgen.yml` 生成回推）。

2026-08-13 在上游基线 `fbfdcef81` 上的实测结果：`go build ./...` 通过；`service`、`handler`、`server/routes`、`repository` 四个包的 unit 标签测试全部通过。
