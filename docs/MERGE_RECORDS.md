# 合并记录

## 长期上游合并规则（最高优先级）

本分支是基于 `Wei-Shaw/sub2api` 的轻量二开，目标是尽量缩小与上游的长期差异，而不是同时维护两套相似功能。

后续合并上游代码时统一遵守以下规则：

1. **发现代码冲突时，默认以上游实现为准。** 如果冲突对应的本地改动不是仍然独有且明确需要保留的功能，直接用 `upstream/main` 覆盖本地实现，不继续拼接两套逻辑。
2. **发现上游已经提供相同或相似功能时，直接淘汰二开版本。** 配置、后端服务、数据库、前端页面、测试和文档应成套切换到上游实现，不能只解决文本冲突后留下半套旧代码。
3. **只有上游完全没有的独有功能才继续保留。** 如果确实必须保留，应把改动限制在最小边界，并补充独立测试，避免侵入计费、网关转发、存储等上游高频修改区域。
4. **共享文件按功能归属处理。** 同一文件同时包含上游功能和独有二开时，删除被上游接管功能的本地差异，只保留与独有二开直接相关的最小代码；不得为了保留无关二开而恢复旧版整文件。
5. **合并后必须核验差异。** 对已由上游接管的功能执行 `git diff upstream/main -- <相关文件>`，结果应为空；再运行对应后端、前端测试后完成 merge commit。

发生不确定情况时，处理优先级固定为：

```text
上游正式实现 > 上游后续安全修复 > 本地旧二开 > 历史兼容代码
```

## 2026-12-05：Infini 稳定币结算分位尾差容差

无数据库迁移、无前端改动。说明见 [FORK_FEATURES.md](./FORK_FEATURES.md) 第 18 节。

- 背景：Infini 收银台以 USD 计价、链上 USDT/USDC 收款，上游把链上实收稳定币折回 USD 写入 `amount_confirmed` 时会出现 ±$0.01 级别的汇率/精度舍入尾差；此前 `confirmPayment` 对所有通道一律要求最小货币单位严格相等，导致 Infini 已确认 `paid` 的订单因 1 美分尾差触发 `PAYMENT_AMOUNT_MISMATCH` 拒单。
- 改动：`payment_amount_match.go` 新增 `infiniPaymentAmountsMatch` 与 `infiniRoundingToleranceMinor`，仅在 `confirmPayment` 判定为 `infini` 通道时启用有界最小单位容差（`expectedMinor / 500` 即 `0.2%`，下限 `$0.02`、上限 `$0.50`，极小额不超过应付金额的 `10%`，并对超过两位小数的折算值先按币种精度四舍五入）。容差内履约仍按订单快照发放额度，若实收确认值与快照应付存在尾差，在 `ORDER_PAID` 与 `ORDER_RECOVERED` 审计日志追加 `confirmedAmount`、`expectedAmount`。Stripe、支付宝、微信、易支付、Airwallex 等法币通道及快照自检仍走原有严格相等的 `paymentAmountsMatch`。
- 测试：`payment_amount_match_test.go` 新增 `TestInfiniPaymentAmountsMatchAllowsBoundedRoundingDrift`（小中大额 ±1 美分、亚美分四舍五入、整美元取整放行，以及少付/超上限多付/极小额穿透拒绝）；`payment_fulfillment_test.go` 新增 `TestInfiniPaidOrderFulfillsOnCentLevelRoundingDriftAndAuditsConfirmedAmount` 与 `TestNonInfiniOrderStillRejectsOneCentRoundingDrift`，原有 `TestInfiniLatePaymentRejectsUnderpayAndOverpay` 保持通过。

## 2026-12-02：合并上游 v0.2.27，内容审计排除账户改用上游实现

从 `request-audit` 的 `ff00a753c` 合并 `upstream/main` 的 `4f41f253f`，共同祖先为 `f53641e53`（v0.2.26）。
上游新增 45 个非合并提交、179 个变更文件，版本文件为 `0.2.27`，没有新增数据库迁移。
备份分支为 `backup/request-audit-before-v0.2.27-20261202`。

**与近期二开的重叠只有一处**：上游 #9191（`bf88f07f4`，后续 `24b70236d`、`854b16dfe`）与二开分支
`perf/content-moderation-hotpath`（`4074d3b37`、`a56ed6f9f`，2026-12-01 经 `3afccf1a9` 并入）实现的是同一功能——
内容审计的排除账户豁免与同步前置拦截的热路径优化。直接合并时 16 个冲突文件全部落在这一功能上。

逐项对比后采用上游实现：

| 对比项 | 上游 v0.2.27 | 二开分支 |
|---|---|---|
| 设计 | 运行时快照、放行缓存、singleflight、零拷贝哈希、选号后按账户豁免 | 相同 |
| 对方没有的修复 | 排除账户不再压制 image_safety / cyber_policy 的记录、封禁计数与通知；超过上限的多图不复用放行缓存；账户搜索按字符截断、清洗非法 UTF-8；账户目录查询并入仓储接口并传递错误；后台 worker 可 `Stop` | 换号重放的裸字符串输入可被提取；已审轮次重试不重审；重置不丢 `ops_account_id`；审计后释放请求体副本；singleflight 内 recover |
| 同机基准（200 条历史消息提取 / 放行缓存命中） | 约 81 µs / 2.9 µs | 约 57 µs / 2.3 µs |
| 后续维护 | 上游后续修复直接适用 | 每次上游改动都要手工合并（本次即 26 处、623 行冲突集中在 `content_moderation.go`） |

二开版只在微秒级基准上快约 25–30%，相对一次上游请求的耗时可以忽略；上游版多出的修复里，排除账户压制上游判定的封禁计数
属于策略错误。因此按长期合并规则整套切换到上游实现，再把上游仍然存在的 5 处问题的修复补到上游代码上：

1. `01151543a` 回滚 `3afccf1a9`（二开版整体移除）；
2. `a322632c3` 合并上游，无文本冲突；唯一的编译适配是上游新增的 `openai_alpha_search_test.go` 按二开
   `NewOpenAIGatewayHandler` 签名补两个 `nil`；
3. `37d325fc0` 在上游代码上重新应用 5 处审查修复及 3 个回归用例，相对上游只多 3 个生产文件、约 30 行，
   保留要点见 [FORK_FEATURES.md「上游合并冲突高发点」第 10 项](./FORK_FEATURES.md#上游合并冲突高发点)。

其余上游改动与二开没有功能重叠，全部自动合并：独立 alpha search 遇 API Key 上游 400 时故障切换（`df3c42814`）与二开的
同步请求开关（第 20 节）互补，开关仍负责 `/v1/responses` 并避免先打一次必然失败的请求；账号级自动停调阈值扩展到所有平台
（`f34df0e31`）与首输出保护（第 19 节）是不同功能，只是同在账号弹窗里。Ent 与 Wire 重新生成后无差异；
三个 Dockerfile 与 `go.mod` 的 Go 版本一致（1.27.4）。

**本地验证（三次提交之后的工作树）**

- 后端：`go build ./...`、`go vet -tags=unit ./...`、`go test -tags=unit ./...`（61 个包）、
  `go test -tags=integration ./...`（55 个包，真实 Postgres / Redis 容器）、与 CI 同版本的 golangci-lint v2.14.0（0 个问题）全部通过。
- 前端：`vue-tsc --noEmit`、`eslint`、`vitest run`（412 个文件、3465 个用例）、`pnpm run build` 全部通过。
- 未在本地运行：镜像构建与 e2e；未操作生产部署。

## 2026-12-01：模型广场内嵌页加固

分支 `fix/plaza-embed-robustness`，只改 `ModelPlazaView.vue`。来自对 2026-11-27 内嵌改动（`78e738417`）的审查：

- 高度消息此前只校验来源域名，同源的其他窗口（例如另开的官网页面）也能改 iframe 高度与握手状态；现在还要求
  `event.source` 是本页 iframe。
- 此前 8 秒内 iframe 未触发 `load` 就整块换成超时面板并卸载 iframe，慢网络下本可加载完成的页面被中断；现在超时面板只替换
  骨架屏，iframe 保留，加载完成后自动显示。
- 新增 `views/__tests__/ModelPlazaView.spec.ts`（4 个用例：超时后保留 iframe 并在加载后显示，登录与未登录两种布局；只接受本页
  iframe 且来自官网域名的高度消息；收到高度后清除超时提示），并加入 `FRONTEND_CRITICAL_VITEST`。用改动前的页面运行，前 3 个
  用例失败。

## 2026-12-01：MCP 授权接受 scope 列表

分支 `fix/mcp-scope-list`。上线 MCP 后用 Claude Code 实测：`/mcp` 手动认证时授权页报「授权请求无效或不完整」。
原因是 MCP 官方 SDK（1.30）在没有 `WWW-Authenticate` 质询时，按资源元数据 `scopes_supported` 申请全部 scope，
即 `scope=mcp mcp:write`；#21 只接受单个 scope，后端与授权页都把它当作非法请求。#21 之前只声明 `mcp`，没有这个问题。

- 后端 `normalizeMCPOAuthScope` 与授权页 `requestedOAuthScope` 改为接受由 `mcp`、`mcp:write` 组成的空格分隔列表，顺序不限，
  含 `mcp:write` 即视为申请写权限；未知或重复的 scope 仍返回 `invalid_scope`。刷新令牌的防升权判断沿用同一归一化结果。
- 测试：原先断言 `mcp mcp:write` 必须被拒绝的 4 处（服务、handler、路由、授权页）改为断言重复的 `mcp:write mcp:write`
  被拒绝；新增 scope 列表的归一化单测、预览接口两种顺序的用例，以及授权页对本机与外部客户端的默认值用例。
- SDK 刷新令牌时不带 `scope`，无需额外处理。

## 2026-11-30：MCP 后台开关

功能提交 `9c824f4ea`，契约测试补充 `24277875b`，经 PR #24 以 `29a482873` 合入（分支 `feat/mcp-admin-toggle`）。
上游的 MCP 只能靠部署配置 `MCP_PUBLIC_URL` 开关，开启后所有用户立即看到「MCP 接入」
菜单，想临时关闭只能改配置并重建容器。新增系统设置 `mcp_access_enabled`（默认关闭），MCP 需部署地址已配置且开关打开
才开放，切换立即生效。说明见 [FORK_FEATURES.md](./FORK_FEATURES.md) 第 23 节。

- 无数据库迁移：设置项缺省视为关闭。部署了 `MCP_PUBLIC_URL` 的实例升级后 MCP 默认关闭，需在后台打开。
- 测试：新增开关三态（未保存、关闭、打开）对 `ResourceURL` 与发现接口的影响、公开设置需两项同时成立、设置页开关的
  显示与保存。原有 MCP 测试的设置存根加上开关为打开，并补上公开设置读取所需的 `GetMultiple`；公开设置的 MCP 用例
  增加开关关闭与未保存两种情况。
- 首次 CI 失败：`internal/server/api_contract_test.go` 把后台设置接口的完整返回写成快照，新增的 `mcp_access_enabled`、
  `mcp_configured` 不在其中。`24277875b` 在 GET 与 PUT 两处快照补上。**以后新增任何系统设置字段，都要同步改这个快照。**
- 部署要点：开启 MCP 需要三件事同时满足——部署配置 `MCP_PUBLIC_URL`（compose 的 `environment` 需显式传入该变量）、
  后台开关打开、前置的反向代理/CDN 不拦截 MCP 路径。若 CDN/WAF 对 `/api/` 做了认证拦截，需放行
  `/api/v1/mcp`、`/api/v1/mcp/oauth/register`、`/api/v1/mcp/oauth/token`、`/api/v1/mcp/oauth/revoke` 四个精确路径
  （`/.well-known/*` 发现端点同样需要可达）。

## 2026-11-30：MCP 授权页写权限默认值收紧

功能提交 `cd4b1809a`，经 PR #23 以 `e3969f770` 合入（分支 `fix/mcp-consent-write-default`）。只改授权页前端，
无后端、无迁移。说明见
[FORK_FEATURES.md](./FORK_FEATURES.md) 第 23 节。

- 背景：客户端注册是匿名的，名字和 HTTPS 回调地址都可自填。此前任何客户端请求 `mcp:write` 时授权页都默认
  「允许修改」，用户一键同意即交出可创建 API Key 的权限。
- 现在只有回调到本机回环地址（`localhost`、`127.0.0.1`、`[::1]`）的客户端才默认「允许修改」；外部回调默认
  只读，保留写权限请求提示并说明需要用户自行改选。切到管理员范围时操作权限重置为只读。
- 最终权限仍以用户提交的选择为准，后端不变；不带 `mcp:write` 的老客户端行为不变。
- 测试：`MCPOAuthAuthorizeView.spec.ts` 新增本机回调默认可修改、外部回调（含 `localhost.` / `127.0.0.1.`
  开头的外部域名）默认只读、外部客户端由用户手动开启写权限、本机回调但不请求写权限仍为只读、切到管理员
  后重置为只读等用例。原有 4 条「默认选中写权限」用例改用本机回调地址，管理员写权限提示用例按新顺序在
  切换后再选「允许修改」。该测试文件此前不在 `Makefile` 的 `FRONTEND_CRITICAL_VITEST` 白名单里，CI 不执行，
  本次一并加入。

## 2026-11-30：用户前台「纸·墨·金」精修

提交 `2b7097fc8`，纯前端样式，无迁移、无接口改动；说明已并入 [FORK_FEATURES.md](./FORK_FEATURES.md)
「上游合并冲突高发点」第 8 项。

- 仪表盘统计卡片重排（标签在上、数字等宽），兑换码页余额卡与说明卡、个人资料概览、顶栏与资料页头像
  改为暖纸底 + 金色细条 / 墨色块；登录页去掉光晕与网格背景，版权行去掉「All rights reserved.」。
- `DataTable.vue` 表头去掉 `uppercase tracking-wider`，管理端表格同样生效。
- `theme-overrides.css` 新增第 6 段：`from-primary-400/500 to-primary-600` 渐变的按钮与图标块统一改为墨色实心
  （深色为白底或深海蓝），命中账号测试/统计弹窗、模型广场按钮、404、首页、安装向导等 11 处；站内没有
  用该渐变做渐变文字（`bg-clip-text`）的地方，不会出现文字被盖成实色的问题。
- `.btn` 的 `transition-all` 改为只过渡颜色、阴影、位移与透明度。
- 随后修正：仪表盘余额图标框深色底写成 `dark:bg-[#e8a825]/12`，与充值弹窗那处同因（Tailwind 3.4 透明度刻度
  只有 5 的倍数）不生效，改为 `/10`（`4746138ec`）。修正后全前端扫描颜色类的透明度写法，已无不在刻度内的用法。
- CI：该提交的 `shell` 作业两次都因 GitHub 分不到 macOS 运行机器被取消，未实际执行；部署脚本与该作业
  配置自上一次通过的 `8565ae416` 起没有改动。其余作业与镜像构建通过。

## 2026-11-30：充值结算弹窗改版

提交 `c82cd7f5b`，纯前端样式，无迁移、无接口改动。`RechargeCheckoutDialog.vue` 按「纸·墨·金」主题重排：
金额卡片加左侧金色细条与币种标签，人民币/USDT 切换加 `¥`、`₮` 标识，支付方式卡片显示手续费与箭头，
底部支付品牌图标统一放进 42×26 白底小卡（12 个 SVG 同步重绘），并支持 Esc 关闭（支付提交中不响应）。
`PaymentView.vue` 余额颜色与续费弹窗暗色底色同步调整，中文文案「RMB支付」「USDT支付」加空格。

- 随后修正：浅色模式「额外赠送」标签写成 `bg-[#e8a825]/12`，Tailwind 3.4 的透明度刻度没有 12，
  该类不会生成，标签没有底色；改为 `/10`。用 tailwindcss 3.4.19 实测确认 `/12` 不出样式，`/15`、`/35`、`/55` 正常。

## 2026-11-30：合并上游 v0.2.26 与 MCP 授权写权限

两个合并请求先后进入 `request-audit`，最终提交 `4dddf968f`：

- **PR #21（MCP 授权写权限）**：功能提交 `27f6ce8b2`、`29bd94833`，以 `5bb9f6279` 并入。上游只有单一 `mcp`
  scope，本分支新增 `mcp:write`，说明见 [FORK_FEATURES.md](./FORK_FEATURES.md) 第 23 节。上游仓库没有
  同类合并请求或实现，按长期规则作为独有二开保留。
- **PR #22（同步上游 v0.2.26）**：`31ebeb841` 把上游从 `0f6671457` 合并到 `f53641e53`（`VERSION` 0.2.26），
  `4dddf968f` 合入本分支。上游这一段主要是 11-26 至 11-28 的修复与小功能：Antigravity 配额耗尽 429
  立即冷却换号与配额精度、渠道可选向用户展示实际响应模型、代理列表显示出口 IP 与账号数、账号今日
  上游错误统计、Codex v0.172.0 内置提示词、Kimi K3.1、图片安全拒绝计入风控、管理端用量表用户名列，
  以及若干流式、工具调用与 Chat↔Responses 兼容修复；上游同时回滚了更新器强制校验和（#7672）。
- 无新增数据库迁移。
- 冲突与处理：
  - `service/gateway_upstream_response.go`：上游重写了流式事件还原（usage 补丁与分块写回），本地有首输出
    保护的 `observeFirstOutputPayload`。采用上游结构，在首 token 计时前保留该调用。
  - `views/auth/MCPOAuthAuthorizeView.vue` 及其测试：上游 #9027 改用公共 `Select`，与 PR #21 的写权限提示
    冲突。采用上游组件，加回 `aria-describedby` 条件与 `mcp-requested-write-hint`。
  - 三个 handler 测试（`openai_images_safety_test.go`、`openai_responses_passthrough_keepalive_failover_test.go`、
    `openai_responses_tools_failover_test.go`）随上游构造函数新增参数补 `nil`，属编译修正，非文本冲突。
- 验证：`4dddf968f` 的 CI（test、golangci-lint、frontend、shell、release-helpers）、安全扫描与镜像构建全部通过。

## 2026-11-28：全站「纸·墨·金」主题统一

提交 `44b7af1f9`、`981f7f71c`，纯前端样式，无迁移、无设置项。全站配色与官网、Studio 统一为
「纸·墨·金」方案 B+，新增独立的 `frontend/src/styles/theme-overrides.css`（在 `style.css` 之后引入）。
改动范围见 [FORK_FEATURES.md](./FORK_FEATURES.md) 开头的 2026-11-28 说明，合并注意见「上游合并冲突高发点」
第 8 项。`981f7f71c` 的 CI、安全扫描与镜像构建通过。

## 2026-11-27：官网价格与状态对接

提交 `78e738417`、`bcaf88d59`、`9bacfe4c9`、`39bee89db`、`f2634c46b`、`6fc84ba18`，以及 11-28 的测试修正
`e41d8d167`。无数据库迁移；新增设置项 `group_status_enabled`（默认关闭）与环境变量
`SITE_STATUS_ENABLED`（默认关闭）。

- 模型广场改为内嵌官网价格页，CSP `frame-src` 强制包含官网域名。
- 新增内部状态接口 `GET /api/v1/internal/site/status`，直接按请求日志与错误日志统计非专属分组的
  半小时可用率，只接受回环或私网来源。
- 新增用户侧「分组状态」页，内嵌官网状态页，与上游「渠道监控」开关相互独立。

细节见 [FORK_FEATURES.md](./FORK_FEATURES.md) 第 22 节。

## 2026-11-26：全站字体改为 Plus Jakarta Sans

提交 `a394e244e`（全站字体）、`893feab3e`（广场改用主题色）、`c58aa9e50`（暗色对比度、字体预加载、JetBrains Mono）、
`5d4e5a089`（广场价格比较修正）。模型广场引入 Plus Jakarta Sans 后，按要求推广到全站：`main.ts` 全局引入、
`tailwind.config.js` 的 `fontFamily.sans` 置于首位、`style.css` 为 `table` 启用等宽数字，
`PlazaCatalog.vue` 去掉原先的局部引入与 scoped 字体声明。说明见 FORK_FEATURES.md 第 21 节。

- 该字体不含中文，中文仍是系统字体；只改变数字、货币符号和拉丁字符的字形。
- 广场价格比较修正（`5d4e5a089`）：低于 1 分的价格显示时只保留一位有效数字，原先划线价和「省 N%」徽章用的是
  取整后的值，0.8 倍分组在 ¥0.0015 的价格上会显示「省 50%」，更便宜但取整后相同的分组价又会丢掉划线。改为用
  未取整的价格比较，取整只用于显示；节省不足 1% 时不再显示「省 0%」。见 `plazaCatalog.ts`、`PlazaPriceSheet.vue`
  与 `plazaCatalog.spec.ts`。
- 同日把模型广场目录的强调色从 2026-11-25 引入的橙色系改为站点主题的 `primary` 色阶
  （`PlazaCatalog.vue`、`PlazaPriceSheet.vue`，仅替换颜色类），与全站按钮、徽章、选中态一致。
- 同日补充全站字体与明暗对比度收口：
  - 新增自托管 `JetBrains Mono Variable` 作为全站等宽字体（终端、API Key、代码块），与
    `Plus Jakarta Sans Variable` 统一收拢到 `frontend/src/styles/fonts.css` 并裁剪为仅打包
    `latin` 子集（27.3 KB + 40.4 KB）；`vite.config.ts` 新增 `preloadPrimaryFont()` 在构建时
    为 `Plus Jakarta Sans` 自动注入带 `crossorigin` 的 `<link rel="preload">`；`onboarding.css`
    改为继承全局字体。
  - 修复模型广场暗黑模式下 `primary-900/*` 与 `primary-800` 相对 `dark-800` 几乎隐形的问题，
    平台分类 Tab 改为 `--tab-accent` + `color-mix` 明暗自适应，次级文案与官方参考价升至
    `text-gray-500 dark:text-dark-400`，分组卡片折扣/倍率补齐 `tabular-nums`。
  - `tailwind.config.js` 提亮 `primary-400` 至 `#6c94ec`；修复 `HomeView.vue` 暗色终端 `.code-url`
    与 `OpsSwitchRateTrendChart.vue` 暗黑折线偏暗问题；将 `HomeView.vue`、`AuthLayout.vue` 残留
    上游青绿网格统一为藏青系淡网格。
- 验证：模型广场单测（5 文件 93 用例）、`check:i18n`（3 用例）、`vue-tsc -b`、`vite build` 与
  本地 `Dockerfile`（`node:24-alpine` + `pnpm@9 --frozen-lockfile`）多阶段构建全部通过。

## 2026-11-26：OpenAI API Key 账号同步请求开关

独立功能提交 `9ffc80e8b`（及测试注解 `628a9cf4d`），不涉及上游合并，无数据库迁移。
背景、调度规则、关键文件与测试见 [FORK_FEATURES.md](./FORK_FEATURES.md) 第 20 节。

- 触发原因：一个 OpenAI API Key 中转上游自 2026-11-25 起对所有非流式 `/v1/responses` 与
  `/v1/alpha/search` 返回只含「请求被拒绝」的 HTTP 400，流式请求正常。该 400 与客户端
  请求本身有误时无法区分，网关按原样返回，不换号。
- 取舍：不做「按报错内容识别后换号」。已见到的拒绝文案不止一种，且每个同步请求都要先被
  拒一次；改为账号级显式开关，在选号阶段直接跳过。
- 范围只含 OpenAI 平台 API Key 账号，且只拦网关会以同步方式转给上游的两类请求。非流式
  `/v1/chat/completions` 与 `/v1/messages` 由网关以流式请求上游，不在范围内。
- 验证：`go test -tags=unit ./...`（61 个包）与 `go vet`（unit、integration 标签）通过；
  前端 `vue-tsc --noEmit`、`check:i18n`、账号弹窗两个测试文件（141 个用例）通过。
  首次推送的 CI 因测试文件一处 `SA1012`（向函数传 nil Context 的防御性用例）在
  golangci-lint 失败，`test`、`frontend`、镜像构建与安全扫描通过；`628a9cf4d` 按
  `http_upstream_profile_test.go` 的既有写法加注解后 CI 全部通过。
- 发布：2026-11-26 随 `9ffc80e8b` 的镜像部署生产。对受影响账号关闭开关后的约 17 分钟内，
  同分组 72 次同步 `/v1/responses` 与 40 次搜索请求全部落在其它账号，该账号 0 次；
  其流式请求照常（1811 次）。同一时段内同步 `/v1/chat/completions` 样本过少，未单独验证。

## 2026-11-25：合并上游 v0.2.25、模型广场版式与 Infini V2 认证

**合并上游 v0.2.25（`906dfb2d7`）**

从 `request-audit` 的 `77cbfe706` 合并 `upstream/main` 的 `0f6671457`，共同祖先为
`2af3f1e15`。上游新增 77 个非合并提交、266 个变更文件，版本文件为 `0.2.25`，**无新增迁移**。
在独立 worktree 的临时分支上合并，验证后快进到 `request-audit`。

10 个冲突文件的处理：

| 范围 | 处理 |
|---|---|
| `repository/account_repo.go` 的 `lockAndMergeAccountProbeExtra` | 上游 `upstream_billing_group_sync_enabled` 与二开首输出保护两列并存：上游列在前、二开两列在最后，`SELECT` 与 `rows.Scan` 顺序一致 |
| `account_repo_grok_managed_extra_test.go`、`account_repo_opencode_go_usage_test.go`、`account_repo_upstream_billing_probe_update_test.go` | sqlmock 列清单与行数据按上面的合并顺序补齐二开两列 |
| `service/openai_gateway_messages.go`（两处） | 二开 `observeFirstOutputPayload` 与上游 `outputSlots.Observe` 都保留 |
| 中英文 `admin/overview.ts` | 保留二开 `openaiRealtime` 文案块，`ultrafastHint` 采用上游更新后的文案 |
| 中英文 `dashboard.ts`、`CreateAccountModal.spec.ts` | 两侧新增的键与用例都保留 |

无文本冲突但需要适配的地方：

- 上游给 `Account.ApplyHeaderOverrides` 增加了 `context.Context` 参数（请求头覆写支持身份
  变量）。二开独有的三处调用补上上下文：`openai_realtime.go`、`account_test_service.go`
  的 Realtime 连通性测试、`grok_media.go` 的视频转存取源。
- 上游新增的 `gateway_compat_effort_policy_test.go` 按二开 `NewOpenAIGatewayHandler` 签名补两个
  `nil`；`gateway_key_billing_test.go` 的二开用例按上游 `newKeyBillingRouteTestRouter` 新签名补
  `nil`；`account_repo_first_output_integration_test.go` 按上游 `NewAdminService` 新增的
  `userPlatformQuotaRepo` 参数补 `nil`。

Ent 与 Wire 重新生成后无差异。`go mod tidy` 只会删掉 `github.com/google/subcommands`，
该依赖是 `cmd/server` 的 wire 生成所需，保留。上游的模型广场改动只有
`PlazaModelPricingTable.vue` 的复制按钮，与二开对该表的排序、视频单位两处差异共存；
二开的目录组件未受影响。

**模型广场版式与信息（`bba00218a`、`5a605cb1a`）**

登录后目录的版式、字体、分组计费信息标签及阶梯/分时逐模型展开，内容见
FORK_FEATURES.md 第 17 节。新增前端依赖 `@fontsource-variable/plus-jakarta-sans`；
`pnpm-lock.yaml` 只追加该包的三处条目（pnpm 9.15.9 重写锁文件时会去掉既有的 `libc`
字段，已手工还原，避免无关改动）。仅展示层，未改后端接口与计费。

**Infini V2 认证（`76b35f06e`）**

Infini 通知收单 API 的 HMAC 认证于 2026-11-30 停用。`infini.go` 增加 Ed25519 签名与
`/v2/acquiring` 路径，按实例是否配置私钥选择；旧版 HMAC 保留为过渡。细节见
FORK_FEATURES.md 第 18 节「认证」。官方文档对 V2 查询订单的返回字段有两种写法，实测为
`{code,message,data}` 包裹加 `order_amount` / `order_currency` / `amount_confirmed`。

**验证**

- 后端：`go build ./...`、`go vet`（unit、integration、e2e 标签）、`go test -tags=unit ./...`
  （61 个包）通过；`infini_test.go` 31 个用例通过。V2 签名另以真实凭据对生产接口做过
  只读的订单查询。
- 前端：`vue-tsc --noEmit`、`check:i18n`、`eslint`、`vite build` 通过；`vitest run` 全量
  3353 个用例中 1 个失败，为上游提交 `a95c9e263` 改动样式类后未同步的
  `AccountsView.sparkShadow.spec.ts`，该文件与上游一致，不在 CI 白名单。
- CI：`5a605cb1a` 与 `76b35f06e` 两次推送的 `[FORK] Build & Push Docker Image`、`CI`（含
  integration 与 golangci-lint）、`Security Scan` 全部通过。
- 发布：2026-11-26 部署生产。Infini 生产实例同日切换到 V2 凭据，V2 下单、收银台跳转与
  Webhook 验签经一笔真实订单验证；该笔为少付订单，足额到账后的履约未在 V2 下实测。

## 2026-11-18：合并上游 v0.2.23

合并提交 `77cbfe706`：从 `request-audit` 的 `2e9437877` 合并 `upstream/main` 的 `2af3f1e15`，
共同祖先为 `530c5e3a4`。上游新增 127 个非合并提交、398 个变更文件，版本文件为 `0.2.23`。
在独立 worktree 的临时分支上合并，验证后快进到 `request-audit`。

11 个冲突文件的处理：

| 范围 | 处理 |
|---|---|
| `backend/Dockerfile`、`deploy/Dockerfile` | 采用上游 `golang:1.27.4-alpine`，与 `go.mod` 一致 |
| `backend/go.mod`、`go.sum` | 采用上游（`jsonschema-go` 改为直接依赖），保留 wire 生成所需的 `github.com/google/subcommands` |
| `backend/ent/group.go` | 二开 `allow_realtime` 与上游 `force_openai_ultrafast` 两个字段都保留，随后重新生成 Ent |
| `repository/scheduler_cache.go` | 两侧都把 `openai_capabilities` 加进调度投影，保留一份 |
| `service/antigravity_gateway_compat_stream.go` | 二开 `onFirstOutput` 钩子与上游 `preContentKeepaliveSent` 都保留 |
| `service/openai_gateway_service.go`、`openai_gateway_usage.go` | 采用上游 `OpenAIUsage.billingUsageTokens()`，把二开三个音频 token 字段放进该函数，Realtime 音频计费不变 |
| 中英文 `admin/overview.ts`、`CreateAccountModal.spec.ts` | 两侧都保留 |

需要特别记录的两点：

- **Ent 生成代码的自动合并不可信。** 两侧各给 `groups` 表加一个字段，Git 自动合并后能编译，
  但 `ent/runtime/runtime.go` 中 15 个分组字段的描述符下标各错一位（默认值与校验器会套到
  相邻字段上）。重新 `go generate ./ent` 后修正。
- 上游新增的 `openai_gateway_messages_pre_content_failover_test.go` 按二开
  `NewOpenAIGatewayHandler` 签名补两个 `nil`。

上游迁移：`251_group_force_openai_ultrafast.sql`、
`251_group_usage_rollup_nonblocking_build.sql`、`252_channel_pricing_ultrafast_multiplier.sql`。

**验证**

- 后端：`go build ./...`、`go vet`（unit、integration 标签）、`go test -tags=unit ./...`
  （61 个包）通过。integration 测试未在本地运行。
- 前端：`vue-tsc --noEmit`、`check:i18n` 通过；`vitest run` 全量 3266 个用例中 1 个失败，为
  上游 `2d20707f1` 改动 Ultra Fast 提示文案后未同步的 `groupsOpenAIFast.spec.ts`（上游已在
  v0.2.25 修正），不在 CI 白名单。
- 镜像：本仓库的 GitHub Actions 自 2026-11-02 起未再产生任何运行，2026-11-15 的 v0.2.21
  合并因此没有构建出镜像；手动触发返回 `Actions has been disabled for this repository`。
  2026-11-18 在 GitHub 网页端确认了一项授权提示后恢复（被停用的具体原因未查明），本次镜像由
  `workflow_dispatch` 构建。
  推送包含上游对 workflow 文件的改动，需要带 `workflow` 权限的令牌。
- 发布：2026-11-19 部署生产。因 v0.2.21 未曾上线，启动时一并应用了 `249`、`250`、
  `251`（两份）、`252` 五条迁移；`249` 在 usage_logs 上的索引已存在且有效。部署后对比
  新旧版本 Claude 各主要模型的输入、输出、缓存读取单价一致，未出现有 token 无扣费的记录。Realtime 音频计费在观察窗口内没有
  样本，未在生产验证。

## 2026-11-15：合并上游 v0.2.21（最小合并）

从 `request-audit` 的 `82a938f46` 合并 `upstream/main` 的 `530c5e3a4`，共同祖先为
`d851a3847`。上游新增 105 个非合并提交、538 个变更文件，版本文件为 `0.2.21`。
备份分支为 `backup/request-audit-before-v0.2.21-20261115`。本次按最小合并处理：
只解决冲突和编译适配，不改动任何二开独有文件的行为，也不移植上游可选功能到二开组件。

19 个冲突文件的处理：

| 范围 | 处理 |
|---|---|
| usage_logs 读写（`usage_log_repo_insert.go`、`usage_log_repo_query.go`、三个守护测试） | 两侧加列都保留：上游 `cache_creation_30m_tokens`、`cache_creation_12h_tokens` 在前，二开四个 audio 列在后，`created_at` 仍为末列；共 68 列，占位符到 `$68`，测试尾部下标同步 |
| `billing_service.go`、`openai_gateway_service.go`、`openai_gateway_usage.go` | 上游缓存写入 TTL 字段与二开音频字段并存 |
| `http_upstream.go` | 采用上游 `NewUpstreamAttemptContext` 与 drain 超时签名，保留 `StartFirstOutputProtection` 一行 |
| `constants.go`、`setting_service.go`、`account_test_service.go` | 两侧并存：Realtime 模型与 GPT Image 2.6、公开设置缓存与注册邮箱黑名单缓存、非 GPT 图片模型的 `response_format` 与上游测试尺寸 |
| `image_task_handler_test.go` | 二开 composite / Gemini 用例与上游请求体内存预留用例全部保留 |
| `PaymentView.vue`、中英文 `settings.ts` 的倍率提示 | 保留二开充值档位页面与文案 |
| `SettingsView.vue` | 不恢复上游充值赠送阶梯导入，保留上游新增的 `RegistrationEmailBlacklistEditor` |
| `utils/rechargeBonus.ts` 及其测试（二开已删除、上游修改） | 不恢复上游赠送阶梯工具；因自动合并的设置页引用上游新增的 `formatBalanceRechargeMultiplier`，该路径保留仅含此函数的精简文件和对应用例 |

无文本冲突但需要适配的三处：

- `gemini_images.go`（二开独有）：上游删除了 `extractMaxBytesError`，改用上游
  `requestBodyReadFailure`；413 文案不变，读取超时等按上游分类返回。
- 上游新增的 `openai_images_native_route_test.go`、`openai_images_size_routing_test.go`
  按二开 `NewOpenAIGatewayHandler` 签名补两个 `nil`（请求审计与设置服务）。
- `usage_log_session_id_unit_test.go` 中未进入冲突块的列数与尾序断言同步为 68 列。

Ent 与 Wire 重新生成后无差异；`pnpm install --frozen-lockfile` 通过，依赖文件无需手工处理。
合并前相对上游基线新增的二开文件，除 `gemini_images.go` 的上述编译适配和两份二开文档外零改动。

**已知留待后续**

- 上游充值倍率支持 6 位小数：后端校验和管理端设置页已随上游生效；用户端
  `RechargeCheckoutDialog.vue`（二开组件）的倍率预览仍按 2 位小数显示，本次未改。
- 部署时会执行上游迁移 `249_add_usage_logs_api_key_cost_index_notx.sql`（非事务方式在
  usage_logs 上建覆盖索引，大表耗时较长）与 `250_openai_cache_write_ttl.sql`。

**本地验证（合并提交前）**

- 后端：`go build ./...`、`go vet -tags=unit ./...`、`go test -tags=unit ./...`（61 个包）、
  `go test -tags=integration ./...`（55 个包，含真实 Postgres / Redis 容器）全部通过。
- 前端：`vue-tsc --noEmit`、`eslint`、`vitest run`（400 个文件、3233 个用例）、`pnpm run build` 全部通过。
- 未在本地运行：golangci-lint（本机二进制由 Go 1.26 构建，无法加载 Go 1.27.3 目标）、
  镜像构建与 e2e；未推送、未发布镜像、未操作生产部署。

## 2026-10-31：合并上游 v0.2.19 基线并发布首输出保护（2026-11-01 补录）

上游合并提交 `8be4a2174` 的两侧父提交为 fork `acda2e793` 和上游 `d851a3847`。
合并后的版本文件为 `0.2.19`，基线还包含该版本标签之后的管理 MCP、OAuth 透传修复、
MCP SDK 与 vue-i18n / decode-uri-component 安全更新。按合并提交说明解决了 Wire、
Ent、依赖和导航冲突，重新生成 Ent runtime descriptors，并适配 vue-i18n v11 与月末
日期测试。本条是依据提交历史补录，不把后续远端变动算作已经合并。

首输出保护沿用已有临时不可调度机制，功能与修复提交如下：

| 提交 | 内容 |
|---|---|
| `6267b286b` | 慢首输出累计触发账号暂停，以及 Telegram 设置和告警 |
| `3f00bb6fd` | 检测、并发写入与恢复行为加固 |
| `22bfeaf8a` | follow-redirects 升至 1.16.2 |
| `637eac543` | 首输出保护静态检查修复 |
| `e58fc4116` | 首输出阈值、暂停时长、统计窗口可配置 |

最终默认值为 30 秒 / 暂停 5 分钟 / 10 分钟窗口，累计 3 次触发；低于阈值清零，
等于阈值中性。设置支持账号新增、编辑和批量编辑，TG 与暂停详情显示触发时实际参数。
配置变更和手动恢复通过恢复代次隔离旧计数及在途请求，覆盖 A→B→A；已生效暂停
保留原恢复时间。首输出功能不新增数据库迁移。完整现状、字段与合并注意见
[FORK_FEATURES.md 第 19 节](./FORK_FEATURES.md#19-首输出异常保护与-telegram-通知2026-10-31)。

**发布验证（代码提交 `e58fc4116`）**

- [CI 41228954863](https://github.com/pigzwy/sub2api/actions/runs/41228954863)：
  前端检查、Go lint、后端单元及集成测试、发布辅助与 shell 检查全部成功。
- [Security Scan 41228954890](https://github.com/pigzwy/sub2api/actions/runs/41228954890)：成功。
- [镜像构建 41228954856](https://github.com/pigzwy/sub2api/actions/runs/41228954856)：成功。
- 发布镜像：`llpig/sub2api:request-audit-e58fc4116`（`linux/amd64`）。
- manifest digest：`sha256:b7dbddb8e27027b2b5b983642f05a0e171aa8b24feae3369c2635502fc1c6e50`。
- 镜像已拉取并以 `-version` 核验：`Sub2API 0.2.19 (commit: e58fc4116, built: 2026-10-31T18:20:43Z)`。

完成镜像发布和验证，未操作生产部署。本次补录只更新二开文档，继续使用上述已验证镜像。

## 2026-10-23：合并上游 v0.2.18

从 `request-audit` 的 `e8932624a` 合并 `upstream/main` 的 `5c185c5c5`，共同祖先为
`b0a02a330`（v0.2.17）。Git fetch 与 GitHub API SHA 一致；上游新增 45 个提交、
114 个变更文件。合并前已快进同步远端自定义菜单位置更新，备份分支为
`backup/request-audit-before-v0.2.18-20261023`。

四处文本冲突：Chat Completions / Responses handler 采用上游 `submitForwardUsage`
闭环，在成功或流式错误但已观测到 usage 时结算，同时保留二开的审计 request ID；
failover 分支不重复提交。package.json 与 pnpm lock 保留双方安全约束，包括 fork
的 nanoid 下限、follow-redirects 1.16.1 精确版本及上游新增的版本范围下限。

采用上游 OpenAI overload / 断流处理、Gemini 生图开关门控、Vertex service-account
配额、调度快照与用量性能优化、Grok Fast 定价、账号筛选持久化。快照仅复制顶层，
复核独有 Realtime / 诊断 / 计费路径未见原地修改共享 map；能力投影仍含
openai_capabilities。没有恢复已被上游接管的旧实现。

合并前 124 个 fork 独有文件全部保留，内容未变（本次随后仅更新两份二开文档）。
菜单分类、自定义菜单位于仪表盘下、黄/藏青主题、联系我们与品牌缓存安全修复、
¥10 易支付、充值档位与赠送、Infini、模型广场展示、签到、媒体存储继续保留。
请求审计/本地直答、Realtime、音频拆项计费、Gemini Images 与 Studio 装配均在。

新增上游迁移 `246_enable_gemini_image_generation_groups.sql`：部署执行时，会把现有
gemini / antigravity 分组的 allow_image_generation=false 改为 true；这是上游的
有意配置迁移，**不包含 composite 分组**。需保持关闭的 Gemini 系分组应在升级后重新
关闭。既有迁移、Ent schema/生成代码和 Wire 装配未改写，不引入支付 bonus_amount
字段及迁移。Go 与三个 Dockerfile 仍为 1.27.3，保留 DOMPurify / follow-redirects
安全升级；把本轮修改的 groupsImagePricing.spec.ts 补入前端 CI 白名单。

本机只做差异、冲突标记、依赖锁元数据及二开边界静态核验；不运行应用构建、测试或
安装前端依赖。完整 CI、安全扫描与镜像结果以本次最终提交的 GitHub Actions 为准，
写入本记录时尚待验证。本次不部署、不重启生产、不执行数据库迁移。

## 2026-10-23：侧栏分组、联系我们和站点配色进入 request-audit

从 `ec8cfffaf` 合入 `cursor/user-sidebar-groups-3558` 与 `cursor/tab-site-branding-3558`。
没有改扣费、余额或支付回调。¥10 易支付规则保持不变。

侧栏：普通用户按 API、账单、其他分组，仪表盘单独在最上面。管理员管理菜单不动，
个人账户区用同一套三组。联系我们是弹窗，后台可上传二维码；「在侧栏显示联系我们」
默认关闭。客服联系方式卡片在系统设置「通用」页最下面。

配色：浏览器标签使用系统设置里的站点名称和 Logo，刷新时先用上次保存的名称和 Logo。
整站主色从青色改为 Logo 的黄和藏青，只替换色值。

## 2026-10-21：广场展示与 ¥10 易支付一并进入 request-audit

`request-audit` 已含 `6505d1ddd`：余额充值正好 ¥10 时只走易支付，卡片必须由后台充值档位配置，代码不再预置这张卡。
本次把 `cursor/plaza-image-price-display-3558`（含分类标签）合并进来，不改扣费和支付回调。

广场展示：`$1 = ¥1`，分组价 = 官方价 × 分组倍率。分类名为 Zhipu、Minimax，Image/Video 固定最后。
图片按 1K/2K/4K 以「/ 张」展示，视频按分辨率以「/ 秒」展示。模型按版本号从新到旧。
功能边界见 [FORK_FEATURES.md](./FORK_FEATURES.md) 第 16 节 ¥10 条目和第 17 节。

## 2026-10-16：合并上游 v0.2.17

从 `request-audit` 的 `aeef107cc` 合并 `upstream/main` 的 `b0a02a330`，
共同祖先为 `4d9ac3e48`（v0.2.16）。Git fetch 与 GitHub API 的上游 main SHA 一致；
上游新增 48 个提交、153 个文件变更。合并前备份为
`backup/request-audit-before-v0.2.17-20261016`。

自动合并没有文本冲突，24 个上游变更文件与二开差异重叠。按功能复核支付、网关、
Realtime、音频计费、模型清单及前端入口，未发现需要手工修改业务代码的合并问题。
合并前 113 个 fork 新增文件全部保留，业务文件内容不变；本次仅更新其中两份二开文档。
上游独有文件逐字采用上游版本，没有新增业务代码分叉。

采用上游 EasyPay 验签后由同一商户实例查单确认、订单类型白名单、退款 pending 期间
保留余额/订阅扣减并在失败终态归还、支付宝退款状态查询，以及 Stripe 从浏览器中匹配
订单的恢复快照读取 client_secret。原充值套餐、固定/百分比赠送、倍率、Infini 实付
汇率及旧订单冻结到账额不变；不引入此前排除的支付 bonus_amount 字段及迁移。

采用 Gemini 4 Argon 价格与模型目录、兼容入口思考档位及摘要、Vertex 容量重试与账号
错误处理、GPT-5.5 在 ChatGPT/OAuth 订阅通道的退役限制（API-Key 通道保留）、复合分组
OAuth 歧义路由拒绝、Responses created_at 补齐及 Anthropic base URL 修复。
请求审计/本地直答、OpenAI Realtime 显式能力与分组准入、音频拆项计费、Gemini Images、
视频/音频对象存储、签到、Studio 和模型广场二开均继续保留。

本轮没有新增、修改或删除数据库迁移，Ent schema、Ent 生成代码与 Wire 装配均未变。
Go 与三个 Dockerfile 保持 1.27.2。将本轮修改的 `StripePaymentView.spec.ts` 加入根
Makefile 的前端 CI 白名单；另一修改测试 `useModelWhitelist.spec.ts` 已登记。
上游撤回筛选布局时删除的 `AccountTableFilters.spec.ts` 随上游删除，不恢复旧测试。

本机仅做静态检查：未解决冲突与冲突标记检查、差异 whitespace、二开文件完整性、
迁移/生成代码不变、价格 JSON 和 CI 白名单路径检查。按约定不在本机运行构建、测试、
lint 或安装依赖。完整 CI、安全扫描与镜像构建以本次推送最终提交的 GitHub Actions
结果为准，记录写入时尚待验证；本次不部署或重启生产。

## 2026-10-13：接力完成上游 v0.2.16 合并

从 `request-audit` 的 `12e45a74a` 接手未完成的合并，保留已有暂存结果，
将 `upstream/main` 从共同祖先 `3a6fd1c9d`（`v0.2.15`）合并至
`4d9ac3e48`（`v0.2.16`），上游共新增 79 个提交。合并前备份为
`backup/request-audit-before-v0.2.16-20261013`。

原合并遇到四个文本冲突文件：`cmd/server/wire_gen.go`、
`internal/handler/gateway_handler.go`、`internal/repository/scheduler_cache.go`、
`internal/service/pricing_service.go`。原 agent 已解决这些冲突，并修正自动合并导致的
16 处 Ent runtime 索引错位；接力复核最终字段映射和调用接线后完成合并提交。

采用上游 Gemini 显式缓存（创建、修改、删除、存储计费及修改恢复）、分组多语言字段、
Claude Haiku 5.5 与 Responses 桥接、Vertex 模型接口、模型级限流、计费和前端交互修复。
上游独有功能文件保持上游实现，未另建一套缓存或多语言逻辑；上游已有文档和 workflow
不作 fork 修改，既有 fork 文档、Ent 检查及镜像发布 workflow 继续保留。

请求审计/本地直答、签到、OpenAI Realtime 路由与显式能力准入、音频拆项计费、
Gemini Images、媒体对象存储和独有设置装配均保留。支付继续使用既有充值卡片、
固定赠送、倍率及 Infini 独立实付汇率；百分比赠送仍须管理员主动选择。
旧订单按冻结到账额履约，报价接口与退款/回调链路不改写。
既有排除上游 `241_add_payment_order_bonus_amount.sql` 的支付边界不变。

仅新增以下四个上游迁移，内容与上游一致；既有迁移文件名和字节内容均未改变，
不重命名 fork 的同编号迁移（执行器按完整文件名追踪）：

- `242_group_i18n.sql`
- `243_gemini_cached_contents.sql`
- `244_gemini_cached_contents_channel_usage.sql`
- `245_gemini_cached_contents_mutation_lease.sql`

接力收尾为前端 CI 白名单补充 16 个回归测试路径，白名单共 57 个有效且不重复的文件，
覆盖本轮全部 18 个新增/修改的前端测试及 fork 分组语音定价回归。
同步更新二开基线和 usage_logs 的 66 列读写布局说明。

本机仅执行静态核验：无未解决冲突或冲突标记，工作区/暂存区 whitespace 检查通过；
Ent 分组的 65 个 schema 字段、49 个 runtime 描述符和 69 个生成/迁移列映射一致；
新增缓存服务 provider 与生成 Wire 的调用参数、初始化和退出清理一致；
迁移完整性、价格 JSON 和前端 CI 测试路径检查通过。
未运行 Go/frontend 构建、测试、lint 或依赖安装。完整 unit、integration、frontend、
lint、安全扫描及镜像构建仍须由推送后的 GitHub Actions 验证；此前 v0.2.15 的 CI
成功不代表本次合并已通过。合并提交完成时尚未推送，不部署、不重启生产容器。

随后按用户授权推送合并提交 `cdc94c3aa`，触发 CI、安全扫描和 fork 镜像构建。
补充派发 Ent Codegen，自动提交 `157a91099` 仅将 GroupMutation.Fields 的切片
预分配容量从 67 调整为 68，并补齐 9 行生成工具依赖校验值，未改变字段或业务逻辑。
自动提交带有 `[skip ci]`，因此追加本记录重新触发最终代码的完整 CI 和镜像构建；
最终结果必须以该后续提交的 Actions 为准，不能沿用合并提交或旧版本的成功结果。

另记录一个纯上游缓存计费疑点：创建显式缓存时先按请求 TTL 估算存储费，即使上游返回
更早的到期时间、持久化时已取较早时间，首次存储收费仍使用原估算 token-hours。
相关 handler/service/repository 与上游一致，不属于本轮合并差异；本轮不改写上游计费，
部署启用显式缓存前应单独核验该边界。

## 2026-10-09：合并上游 v0.2.15

将 `upstream/main` 从 `3f1a2ea0a` 合并至 `3a6fd1c9d`（`v0.2.15`），合并前备份为
`backup/request-audit-before-v0.2.15-20261009`。本轮采用上游 Go 1.27.2 与依赖安全
升级、平台清单和 provider profile、Cline/Command Code 平台、协议路由收敛、Claude
计费修复、Web Search 历史重放、前端竞态修复及迁移 `242_drop_platform_check_constraints.sql`。

迁移只移除用户平台配额和复合模型路由的平台 CHECK，改由同一平台清单的应用校验；
渠道监控 provider CHECK 保留。现有 request-audit、请求本地直答、签到、OpenAI
Realtime、Gemini Images、媒体 S3、Infini 支付和百分比充值均保留。共享路由复核确认
OpenAI Realtime 与 Gemini Images 分支未被上游覆盖。

Ent runtime 自动合并采用上游新增平台校验，fork 独有 Ent 表及服务装配均保留。完整
unit、integration、frontend、lint、安全扫描和镜像构建由推送后的 GitHub Actions 验证；
本机仅执行冲突、差异和格式静态核验，不重启生产容器。

合并提交为 `0004634dc`。新增自定义页面竞态测试的 router mock 补齐 fork 使用的
`useRouter`。静态差异检查通过，构建和测试尚未执行：推送后未生成 Actions 任务，
手动触发 fork Docker workflow 返回 HTTP 422，消息为
`Actions has been disabled for this repository.`。尽管权限查询显示 enabled、workflow
显示 active，实际任务派发仍被 GitHub 拒绝；需要恢复 Actions 后补跑完整 CI 和镜像构建。

用户重新开启 Actions 后，手动派发已返回 HTTP 204。追加本记录重新触发同一版本的
CI、安全扫描和 Docker 发布，最终结果以本次推送的 Actions 为准。

## 2026-10-07：审查并整合充值 PR 与最新上游版本号

以远端 `request-audit` 的 `b956a4972` 为基线，整合 PR #8 的结账标识修正与
PR #12 的可选百分比赠送，并合入上游 `3f1a2ea0a`，使 `VERSION` 同步到 `0.2.14`。
合并前备份为 `backup/request-audit-before-review-20261007`。

默认固定赠送、充值卡片、倍率及 Infini 独立实付汇率保持兼容；百分比仅在后台主动
选择并保存后启用。复核现有订单创建、模式切换、金额不符及重复回调测试，旧单继续
按已冻结到账额履约。PR #8 的旧断言按已合并的 Stripe 六标与 USDT 网络标规则调整，
保留当前布局，空通道隐藏标识行。未新增 SQL 迁移或 Ent 字段。

完整 unit/integration、frontend、lint、安全扫描及 Docker 发布通过 GitHub Actions
验证；部署使用最终 `request-audit` 提交的不可变镜像标签。本机仅做源码审查和静态
核验，本次不重启应用或数据库容器。

## 2026-10-07：合并上游 v0.2.14

从 `request-audit` 的 `baad2b2eb` 合并标签 `v0.2.14`（`1400a7b48`）。
相对 v0.2.13（`b8dece900`）上游新增 7 个提交、24 个文件。

采用的上游改动：

- 全新安装不再默认 `admin@sub2api.local`。未设置 `ADMIN_EMAIL` 时生成 `admin-<随机串>@sub2api.local`，并写入启动日志。自动安装校验 `ADMIN_PASSWORD` 为 8–72 字节、`ADMIN_EMAIL` 为可登录邮箱。已有用户的实例不因此阻断启动。
- EasyPay 回调验签只接受标准通知参数，`CanonicalizeReturnURL` 丢掉客户端查询参数，堵住用下单签名伪造支付成功的漏洞（#7881）。到账公式、套餐卡片、固定赠送、充值倍率、Infini 汇率和订单快照没有改。
- 远程 Codex 模型目录生成的配置补上 `api_key_model_discovery`。
- 前端依赖：Vue 升到 `^3.5.43`，补 `source-map-js@<1.2.2` 覆盖，并把 `xlsx` 审计例外延到 2027-01-06。二开原有的 `nanoid@<3.3.18` 覆盖保留。

`backend/cmd/server/VERSION` 上游标签仍是 `0.2.13`，本次不单独改版本号。
无新增 SQL 迁移。不部署、不重启生产容器。

## 2026-10-02：独立增加可选百分比赠送

在保留支付的 v0.2.13 合并提交 `f140e9ec9` 之后，按用户授权在
`feat/recharge-percentage-bonus` 单独实现，目标 `request-audit`。
默认固定赠送及原舍入保持兼容；仅主动选择百分比时按原始充值面额匹配一个最高达标档位，
以倍率后的美元余额计算赠送。后台保留两套配置与现有卡片，可切回固定赠送。
报价、卡片、订单共用服务端规则，订单金额仍在下单时冻结，补回调及模式切换回归测试。
不引入上游折扣、数据库字段/迁移，不改实付汇率或现有回调履约机制。
此项是独立 PR，并非已合并/部署记录；验证由 GitHub Actions 执行。

## 2026-10-02：合并上游 v0.2.13，保留现有支付配置与充值卡片

从 `4bb7a7e36`（已含 v0.2.11）合并 `b8dece900`（v0.2.13），共同祖先
`42bc7f6cf`。Git fetch 与 GitHub API SHA 一致；上游新增 39 个提交。
合并前备份：`backup/request-audit-before-v0.2.13-20261002`。

采用上游 TypeSafe System One 原生协议及平台配额、账号优先级快捷调整、API key 按组
排序、验证码原子计数与一次性哈希重置令牌、公开订单验证限流、Axios 1.20.0、
Grok CLI 身份头、上游错误脱敏，以及删除 API key 后的用量结算修复。

**支付功能例外（用户本次明确要求，优先于通用上游替换规则）**：保留原金额设置、
充值套餐卡片、固定赠送、充值倍率、Infini 独立汇率、报价/快照/到账/退款逻辑。
不采用 v0.2.12 新增的充值百分比赠送/折扣阶梯（`1b1039f4f`、`1aa34d478`），
相关配置、服务、UI、测试、Ent 字段及支付赠送迁移整套排除。已配置的固定赠送继续生效，
不要求管理员改配置。共享设置文件仅保留本次 TypeSafe 配额的非支付更新。

最初在临时验证分支采用阶梯的合并结果未推送到 origin/request-audit；收到用户要求后
已完整撤回，最终支付文件与合并前基线逐字核对。公开订单验证限流属于安全修复，仍采用上游。
后续同步上游不得借同类功能替换之名改动充值规则；确需变更时先说明具体影响。

唯一新增 SQL 为上游 `241_add_typesafe_platform.sql`，扩充平台约束，不修改订单金额。
Go 与三个 Dockerfile 仍为 1.27.0。请求审计/本地直答、Realtime、媒体 S3、签到、
Infini 支付和模型广场排序继续保留。System One 沿用上游原生协议与内容安全审计。

按本机不构建/测试约定，仅做差异、冲突标记和格式静态核验；最终提交的 unit、
integration、frontend、lint 与安全检查由 GitHub Actions 验证。本次不部署或重启生产容器。

## 2026-09-30：合并上游 v0.2.11

先将本地 `request-audit` 快进至远端 `8c4cd8755`（已含 v0.2.8），再合并
`42bc7f6cf`（v0.2.11）。Git fetch 与 GitHub API 的上游 main SHA 一致。
上游相对共同祖先 `a3eb7ef30` 新增 126 个提交，268 个文件变更
（+12,002 / -970）。采用上游并发余额在途预占、复合分组 WebSocket 别名与账号
模型归属约束、风控用户白名单、Claude 额度重置查询/兑换、Sonnet 5.5 和 GPT-6.1 Sol，
以及客户端断开 499、渠道图片价格回退、视频独立倍率与协议转换修复。

5 个文本冲突按功能归属合并：

- `cmd/server/wire_gen.go`：采用上游提前初始化 idempotency coordinator 的顺序，
  注入 Claude reset service 和 composite resolver；保留请求审计、签到、Studio
  模型售价接口及视频/音频存储装配，删除原位置的重复 coordinator 声明。
- `handler/wire.go`：保留 fork 的审计和设置参数，同时注入上游 composite resolver。
- `handler/grok_audio.go`：采用上游余额预占，同时保留复合分组 Realtime 准入及
  语音路径抑制文本利润门的逻辑。
- `service/domain_constants.go` 与 `SettingsView.vue`：上游风控白名单与 fork
  请求审计、本地直答、签到字段并存，默认值和保存链路均保留。

自动合并复核保留 Realtime 调度快照的 `openai_capabilities`、音频 token 三档计价、
Gemini Images/异步任务、独立视频/音频 S3、Infini 支付和充值界面。
模型广场的上游原表采用视频独立倍率修复；用户已确认的二开简化目录展示口径不变。
本轮未发现上游对上述独有功能的完整替代，不恢复已淘汰的旧响应模型计费或备份实现。

本次 v0.2.8 → v0.2.11 无新增 SQL 迁移，Go 与三个 Dockerfile 均为 1.27.0。
上游余额预占默认开启，余额不足以覆盖预估费用的并发请求可能提前被拒绝；这是上游
准入行为变化，不是新增实际扣费。OpenAI Realtime 的独有逐回合 token 路径本轮保持
原有行为，未另行扩展上游的预占估算策略。

本机仅做 gofmt、冲突标记与差异/调用签名静态核验；不执行 Go 或前端构建/测试。
完整 unit、integration、frontend 和 golangci-lint 由推送后的 GitHub Actions 判定。
不部署、不重启生产容器、不执行数据库迁移。

## 2026-09-19：合并上游 v0.2.7

上游从 `881f32026`（v0.2.5）推进到 `1a9d49e16`（v0.2.7），71 个提交、131 个变更文件
（+7,283 / -446）。主要是插件宿主服务与只读状态桥接通道（`backend/pkg/pluginapi` 新增 1,528 行）、
Seedance Ark 原生视频任务 API、兑换码历史分页，以及 antigravity 裸模型名按 thinkingConfig
解析、DeepSeek 思考模式回退、CN coding-plan 配额耗尽 403 暂停、支付配置并发请求等修复。
本轮无新增迁移。

6 处文本冲突，全部在前端，核心是上游新增 `seedance` 端点能力撞上二开的 `realtime` 能力：

- `types/index.ts`：`OpenAIEndpointCapability` 联合类型同时保留 `realtime` 与 `seedance`。
- `components/account/{BulkEdit,Create,Edit}AccountModal.vue`：能力下拉同时列出二开
  「实时语音」与上游 Seedance (Ark)；`allowed` 数组扩为四项；**默认判定保留二开的
  `isDefaultOpenAIEndpointCapabilitySelection`**，不采用上游的内联
  `length === 2 && !includes('seedance')`——后者在加入 `realtime` 后会把
  `['chat_completions','realtime']` 误判为默认选择，导致该能力存不进 `openai_capabilities`。
- `components/layout/AppHeader.vue`：采用上游新增的模型广场顶栏入口。自动合并把上游同批
  新增的 `const modelPlazaEnabled = computed(...)` 漏掉了（模板进冲突、脚本行未落地），
  已手工补回 `docUrl` 之后，否则模板引用未定义变量。
- `views/auth/__tests__/RegisterView.spec.ts`：采用上游重构后的 `appStoreMock`，并在该
  hoisted 对象上补二开需要的 `fetchPublicSettings`（二开功能 5，注册页同样走共享设置缓存）。

上次为二开补的 `handler/grok_media_slots_test.go` 参数占位本轮被上游改动 22 行，
合并后仍为 11 参数、与 `NewOpenAIGatewayHandler` 签名一致，未被覆盖。

上游本轮修好了上次遗留的两个前端红测试（`ChannelMonitorView.grok.spec.ts` 的 provider
数量、`GroupsView.codexManifest.spec.ts` 的 Pinia 初始化），fork 侧当时未改动这两个文件，
现在自动消解，印证了「上游自身问题不在 fork 修」的处理方式。

本机核验：`go build ./...` 通过；`gofmt` 全仓干净；`vue-tsc` 零错误；
前端 `vitest run` 308 个文件 2,322 项全部通过；
后端 unit 测试 `service` 外七个包全通过。唯一失败仍是上游自带的
`TestOllamaProbeCallback_StaleLongDoesNotOverrideNewShort`（本轮上游未改动该文件，
2026-09-15 已用 upstream worktree 验证在纯上游同样失败），继续保持 fork 侧零改动。
Go 与三个 Dockerfile 同为 1.27.0。本次不部署、不重启生产容器。

## 2026-09-15：合并上游 v0.2.5

上游从 `98d86915b`（v0.2.4）推进到 `881f32026`（v0.2.5），197 个提交、447 个变更文件
（+23,038 / -1,538）。采用上游 OpenCode 平台（Zen / GO 账号类型）、站点类型三态开关、
按 provider 过滤 API key 分组、订阅管理批量操作、Ollama Cloud 限额异步重置、
OAuth 生图走原生 Codex Images、WS 连接池常驻读循环、注册二次确认密码、
Gemini 3.7/3.8 Flash、自定义页面隐藏「新窗口打开」按钮，以及 antigravity、deepseek、
grok、responses、batch-image 等一批修复。

12 处文本冲突，按「冲突默认以上游为准，仅保留仍然独有的二开」处理：

- `cmd/server/wire_gen.go`：上游把 `ollamaCloudUsageService` 与 `leaderLockCache` 上移，
  采用上游装配顺序并把 `requestAuditHandler` 补回 `ProvideAdminHandlers`。自动合并遗留的
  第二处 `leaderLockCache :=` 重复声明已删除（编译期暴露，非 wire 重新生成）。
- `handler/dto/settings.go`：`CustomMenuItem` 同时保留上游 `HideOpenButton` 与二开 `OpenMode`。
- `repository/scheduler_cache.go`：候选准入 key 列表采用上游单行写法并新增
  `account_scheduling_threshold`，保留 Realtime 调度快照的 `openai_capabilities`。
- `service/billing_service.go`：改调上游 `applyModelSpecificPricingPolicyEx`（含 `pricingAt`），
  保留音频三档价与缺 read 档回退到 creation 档的逻辑；缓存读取改为先切图片缓存 token
  （上游分价）、再切音频缓存 token（二开），余下按文本缓存价，总额仍记入 `CacheReadCost`。
- `service/openai_gateway_usage.go`：采用上游 `ImageInputTokens` 扣减缓存读取的写法，保留音频三列。
- `service/pricing_service.go`：LiteLLM 条目结构体同时保留上游 `cache_read_input_image_token_cost`
  与二开音频四价，解析分支一并合并。
- `layout/AppHeader.vue`、`layout/AppSidebar.vue`：采用上游站点计费模式文案与
  `purchaseNavLabel`，保留二开 `flagModelPlaza` 侧栏项。
- `i18n/{en,zh}/admin/settings.ts`：上游 `hideOpenButton` 与二开 `openMode*` 并存。
- `views/admin/SettingsView.vue`：自定义菜单类型同时带 `hide_open_button` 与 `open_mode`。
- `views/user/PaymentView.vue`：采用上游 `v-else-if` 分支链与订阅开关门控；
  **保留**二开的 `tabPayAsYouGo` / `tabMonthlyPlan` tab 文案（经作者确认属独有二开，
  上游 `tabTopUp` / `tabSubscribe` 不采用，`PaymentView.spec.ts` 里三处上游断言已随之改回）；
  **未采用**上游在充值 tab 内新增的「充值账户」卡片，因为二开已把同样信息
  放在页面顶部的 `recharge-balance-card`，重复展示与 fork 既有结账改版冲突。
  顶部卡片的显示条件 `paymentPhase === 'select' && !selectedPlan` 按作者要求保持二开原样
  （曾短暂加过 `activeTab === 'recharge' && tabs.length > 0` 门控，已撤除）；
  受此影响的两处上游断言 `not.toContain('payment.rechargeAccount')` 改判充值 tab 正文是否渲染
  （该 tab 必渲染 `payment.notAvailable` 或 `selected-payment-method` 之一），语义等价。
  最终 `PaymentView.vue` 相对二开只多出上游 `9d475f9ed`（站点类型三态开关）与
  `8c56eabcd`（续费弹窗滚动）两个提交的代码，无本次合并自创的改动。
  二开结账改版（Extra 徽章 `extra-bonus`、`CHECKOUT_METHOD_BUTTON_CLASS` 方法按钮、
  档位网格）本轮上游未改动同文件，逐字保留。
  侧栏购买入口改用上游 `purchaseNavLabel`，默认站点类型下仍取 `nav.buySubscription`，
  与二开原文案一致，仅在站点类型切成「仅充值」「仅订阅」时变为「充值」「订阅」。

两处上游测试桩需要适配二开生产代码（生产代码未改）：
`auth/__tests__/LoginView.spec.ts` 的 app store 桩补 `fetchPublicSettings`（二开功能 5 从共享
设置缓存读取公开设置）；`user/__tests__/CustomPageView.spec.ts` 的 `vue-router` mock 补
`useRouter`（二开功能 7 的打开方式用到 `router.back/replace`）。

新增迁移 `238_opencode_go_platform.sql` 与 `238_purge_unlimited_user_platform_quotas.sql`
均逐字来自上游，同号并存是本仓库既有形式，与二开迁移无文件名冲突，不删除用户、余额或订单记录。
Go 与三个 Dockerfile 同为 1.27.0。`update_service.go` 的 `githubRepo` 本轮上游未改动，
仍为 `Wei-Shaw/sub2api`（该分支历史上从未改成 `pigzwy`，`FORK_UPSTREAM_MERGE.md` 相关条目已过时）。

两处后端测试的构造函数调用需要补参数：上游给 `NewGatewayHandler` 增加了 `settingService`、
给 `NewOpenAIGatewayHandler` 增加了 `settingService` 与 `opsService`。
`server/routes/gateway_models_pinned_test.go` 里 fork 原有的那对调用被自动合并按上游版本覆盖，
已恢复为 16 / 11 参数（与合并前 fork 版本逐字一致），上游本轮新增的第二个用例同样补齐；
上游新增文件 `handler/grok_media_slots_test.go` 不知道二开多出来的 `requestAuditLogService`，
补 nil 占位。三处均只改测试，生产代码未动。

本机核验：`go build ./...` 通过；`gofmt` 全仓干净；
`go test -tags unit ./internal/handler/ ./internal/server/routes/` 通过；
`./internal/repository/`、`./internal/handler/{admin,dto,quotaview}`、`./internal/service/openai_ws_v2` 通过；
前端 `vitest run` 2,255 项中 2,253 通过。

剩余 3 项失败均为上游自身问题，已用 `upstream/main` 独立 worktree 验证同样失败，与本次合并无关：
`service` 包的 `TestOllamaProbeCallback_StaleLongDoesNotOverrideNewShort`（上游新增 Ollama Cloud
异步限额重置的 CAS 用例，确定性失败，非偶发）；`admin/__tests__/ChannelMonitorView.grok.spec.ts`
仍断言 8 个 provider，而上游新增 OpenCode 后已是 10 个；
`admin/__tests__/GroupsView.codexManifest.spec.ts` 缺少 Pinia 初始化。
三个文件与上游逐字一致，未在 fork 侧改动，留待上游修复以免扩大长期差异。
本次不部署、不重启生产容器。

## 2026-09-09：模型广场目录与上游 v0.2.4

先将 `cursor/model-plaza-sidebar-3558`（PR #2，原审查版本 `ce7651132`，
小修 `18cb70d5c`）合入 `request-audit`（`52d50eac3`），再同步上游
`98d86915b`（v0.2.4）。模型广场按用户确认保留现有价格数字，只修复不兼容单位
的官方对比、限定输入价比较、补充基础展示说明和 CI 测试登记。详见功能清单第 17 节。

上游相对 v0.2.3 更新 70 个提交、266 个文件（+5,696 / -726），采用 MiniMax 平台、
Image 2.5 与 OAuth 生图主控模型修复、HTTP/2 保活、代理编辑与备用代理修复、
Grok 媒体资格管理、模型广场有效订阅可见性、支付帮助 Markdown 与注册开关等实现。

4 处文本冲突：OpenAI 默认模型表保留 Realtime 并加入 Image 2.5；公开设置注入采用
上游排行榜开关并保留签到；登录页采用上游注册入口条件、继续从共享设置缓存读取；
自定义页面保留外链打开模式并采用上游拖动按钮。渠道缓存 pub/sub 构造器与装配同步，
Realtime 调度快照的 `openai_capabilities` 保留。支付确认、到账快照及独有媒体存储未删除。

新增迁移 `237_add_minimax_platform.sql` 扩充平台 CHECK 约束，无二开迁移文件名冲突，
不删除用户、余额或订单记录。Go 与三个 Dockerfile 同为 1.27.0。本次不部署或重启生产。
本机仅做静态检查和 gofmt，构建、单元/集成测试、前端与 lint 交由合并提交的 GitHub CI。

## 2026-09-09：合并充值档位及支付审查修复

将 `cursor/fix-recharge-credit-e227`（`4229d4182`，包含原充值页分支及后续修复）
合入 `request-audit`，自动合并无冲突。采用服务端「充值金额 × 倍率 + 档位赠送」
计算及订单到账额快照，确认框先选支付方式、刷新币种与金额预览，再独立确认下单。
保留既有回调验签、金额校验、履约幂等及退款管线；本次无数据库迁移。
功能配置、资金边界和回归用例见 `FORK_FEATURES.md` 第 16 节。

源提交的 GitHub Actions `34331416935` 已通过 test（unit + integration）、
golangci-lint、shell、frontend；合并提交的 CI 与生产分支镜像由推送后另行验证。
本机不执行构建或测试，本次不部署、不重启生产容器。

## 2026-09-08：合并上游 v0.2.3

上游从 `b7dba6267` 推进到 `772a0382f079676983c06f24b0d41e09139a8462`
（v0.2.3），9 个提交、22 个变更文件（+1,517 / -24 行）。Git fetch 与 GitHub
API 的 main SHA 一致。采用上游 Ollama Cloud 的 Anthropic Bearer 鉴权、Messages
URL 归一化及跨协议 DeepSeek 输出长度限制，并补齐账号测试模型的显示名称。

自动合并无冲突。唯一与二开共同修改的生产文件为
`backend/internal/service/account_test_service.go`：保留上游模型名称补全和四参数
鉴权 helper 调用，同时保留独有 OpenAI Realtime 探测与 GPT Image 测试兼容。
其余上游变更原样采用，没有新增与二开重复的功能；合并后相对上游为 235 个差异文件。

新增迁移 `236_group_model_allowlist_repair.sql` 修复 235 已登记但实际缺列的数据库：
只有旧列时重命名；两列并存且新列为默认空值时回填旧配置；两列均无时补建新列；
最终确保新列非空及默认值。既有非空新配置不覆盖，不删除业务记录，也不改变
v0.2.2 的白名单准入语义。迁移后仍不可不处理 schema 就直接回滚到使用旧列名的镜像。

本机仅做差异、调用签名与格式静态核验，不执行构建或测试。完整测试、lint、安全
扫描与镜像构建交由 GitHub Actions；本次不部署、不重启生产容器。

## 2026-09-07：合并上游 v0.2.2

上游从 `ab99d56e9` 推进到 `b7dba62678a834080564966c002fd0ca2b328b7a`
（v0.2.2），102 个提交，261 个变更文件（+13,430 / -2,005 行）。采用上游
分组模型白名单、simple mode 基础分组、Astra 推理模式/Ultra 元数据、Claude CLI
版本与 Fable 5.1 兼容、WS 续聊/配额恢复、模型不存在时故障转移、计费修复，以及
备份和迁移共享 advisory lock 的实现。

四个冲突文件为 `cmd/server/wire_gen.go`、`ent/runtime/runtime.go`、
`server/routes/gateway.go` 和 `GroupsView.vue`。备份服务仍提前装配供媒体存储使用，
但构造器采用上游的 `NewPgDumper(cfg, db)`；Ent 白名单字段保持索引 55；前端采用
上游白名单与 Codex ref 重置方式，保留 `allow_realtime`。根路由统一采用上游
`rootRoute` 以执行白名单准入，同时保留 OpenAI Realtime、Gemini Images 和价格接口。
删除本地旧模型解析 helper，采用上游 `requestmodel`；保留 Realtime query 路由并
补测白名单放行公开别名、拒绝未授权 WebSocket 模型。

升级注意：迁移 `235_group_model_allowlist.sql` 将 `models_list_config` 重命名为
`model_allowlist`，配置数据原样保留，语义升级为实际请求准入。此前启用了模型展示
列表的分组，升级后未列入白名单的模型会返回 404；生产更新前应核对图片、视频和
语音的公开模型名是否完整列入。此迁移不删除数据，但旧版应用使用旧列名，不能
把迁移后的数据库直接配回旧镜像而不处理 schema 兼容。

本机仅执行 gofmt 和静态核验，完整验证交由 GitHub CI。上游 Astra 提示词文本的
行尾空格保留原样，不为格式噪声引入额外 fork 差异。

## 2026-09-05：合并上游 v0.2.1

上游基线从 `5097b3145` 推进到 `ab99d56e9626e6cd731592dae8553c9758a0efa2`
（v0.2.1），新增 82 个提交，297 个上游变更文件（+12,622 / -1,033 行）。
采用上游 GPT-6 Astra、ultrafast service tier、固定账号 Codex 模型清单、
Anthropic 推理强度计价、定价文件热重载、图片 URL 回填 Base64 及下载安全检查、
上游请求 ID 查询、精简账号列表、支付对账和调度/WS 修复。

三处文本冲突位于用量日志 INSERT、SELECT 及 Grok media：完整保留上游
`upstream_request_id` 与二开的音频四列，统一 66 个写入参数及 67 个查询列（含 id），
同步列序守护测试；视频内容结果采用上游内联构造并保留 `UpstreamHeaders`，删除本地
同义 helper，独有 S3 转存与重定向继续保留。另修复自动合并未提示的 Ent runtime
索引偏移：`codex_models_manifest_config` 为 schema 字段 56，其后字段顺延至 63。

上游迁移新增请求 ID 列及并发索引、渠道 max 推理倍率列和分组 Codex 配置列。
同数字前缀的迁移保持上游原名，runner 按完整文件名登记，不重命名已有迁移。
请求审计、Realtime 音频计费、媒体 S3、Gemini 图片和 Studio 价格接口继续保留。
本机仅做 gofmt 与静态核验；完整测试、lint 和镜像构建交由 GitHub Actions。

## 2026-09-02：合并上游 v0.2.0

本次将 `upstream/main` 从 `a2fb09260a955676f99cdc92f05469febee82a08`
推进到 `5097b31457e6dc9f49e5f5c9c72b925ce79543b3`（`v0.2.0`），共 60 个提交、
148 个上游变更文件。上游新增分组级 OpenAI Fast / free Fast、按模型推理强度映射、
推理强度超限拒绝或降级、Kimi Responses、Claude Fable 5.1，以及渠道缓存计价、
WebSocket、调度和模型价格界面修复；这些功能全部采用上游实现，没有恢复本地旧逻辑。

本次共有 20 个文本冲突，全部来自二开的 `groups.allow_realtime` 与上游新增的
`groups.force_openai_fast` / `groups.free_openai_fast` 在同一 Group schema、Ent 生成代码、
repository、admin service、鉴权缓存及中英文文案中的相邻改动。三个字段语义正交：
Realtime 控制 `/v1/realtime` 准入，force Fast 控制请求使用 priority tier，free Fast 控制
Fast 请求按 Standard 价格向用户计费。因此以 v0.2.0 的 Fast/reasoning 管线为主体，
同时保留上游没有的 Realtime 字段，并把三字段完整贯通 create/update/select/scan、
管理员 DTO、分组复制与 API-key auth cache。Ent runtime descriptor 的最终索引为
`allow_realtime=48`、`force_openai_fast=49`、`free_openai_fast=50`，其后字段顺延且与
schema/generated Fields 顺序一致。

上游已有的异步图片对象存储继续完全以上游为准；本分支仅保留上游没有的视频/音频
对象存储扩展。静态复核确认请求审计/本地直答、Gemini Images、OpenAI Realtime 与音频
计费、签到、Studio 模型售价接口及稳定 SPA 壳仍在，v0.2.0 未出现这些能力的等价实现。
合并后的工作树相对上游仍有 233 个二开差异文件（+25,465 / -411 行）。

新增迁移 `232_channel_cache_write_1h_pricing.sql`、
`232_group_force_openai_fast.sql`、`232_group_reasoning_effort_over_limit.sql` 和
`233_group_free_openai_fast.sql` 均为安全加列/配置迁移，不删除现有业务数据。
本机仅执行 `gofmt`、冲突标记扫描和 `git diff --check`；Go/前端构建与完整测试交由
推送后的 GitHub Actions CI。

## 2026-09-01：合并上游 v0.1.185

本次将 `upstream/main` 从 `52374af94` 推进到
`a2fb09260a955676f99cdc92f05469febee82a08`（`v0.1.185`），共 26 个提交、
46 个上游变更文件。上游主要增加价格目录 `override_file` 覆盖与数据驱动长上下文
阶梯、Codex priority tier、WebSocket 容量降载/陈旧连接回收、数据库启动重试，
并修复账号统计计价、API Key instructions 和 delegation bootstrap；这些均采用
上游实现。

唯一文本冲突是 `backend/internal/service/billing_service.go`。冲突两侧不是重复
功能：上游在同一结构体初始化处加入 xAI 长上下文“达到阈值即进高档”的语义，
二开在这里接入 OpenAI Realtime 的音频输入、音频输出和音频缓存读取三档价格。
处理时以上游新的目录驱动计价管线为主体，完整保留
`LongContextThresholdInclusive`，同时保留二开的
`AudioInputPricePerToken`、`AudioOutputPricePerToken` 和
`AudioCacheReadPricePerToken` 字段；旧的硬编码长上下文规则没有恢复。

合并后相对上游仍为 233 个二开差异文件（+25,421 / -396 行）。请求审计/拦截、
视频和音频 S3、Gemini 图片、OpenAI Realtime、签到、Studio 模型价格接口和静态
SPA 壳的关键装配均在。本机不执行 Go/前端重型构建，推送后由 GitHub Actions 的
unit、integration、frontend、golangci-lint、security scan 与镜像构建验证。

## 2026-08-31：合并上游 v0.1.184

本次将 `upstream/main` 从 `00d011186` 之后的 170 个提交合入
`request-audit`，上游基线为 `52374af94031f04df8de6fc91deb77a179e04b06`
（`v0.1.184`）。合并结果相对上游保留 233 个文件的独有二开差异（新增
约 25,396 行、删除 394 行）；上游新增的 Codex 路由目录、推理强度与原生
compaction、WebSocket/Realtime、配额与计费修复、模型目录和前端修复均采用
上游实现。

本次有 5 个文本冲突，全部集中在用量日志仓储及 OpenAI 用量记录：

- `backend/internal/repository/usage_log_repo_insert.go`
- `backend/internal/repository/usage_log_repo_query.go`
- `backend/internal/repository/usage_log_repo_request_type_test.go`
- `backend/internal/repository/usage_log_session_id_unit_test.go`
- `backend/internal/service/openai_gateway_usage.go`

处理方式是以上游列序、查询和计费逻辑为主体，同时保留本分支独有的
Realtime 音频用量字段（`audio_input_tokens`、`audio_input_cost`、
`audio_output_tokens`、`audio_output_cost`），并同步更新单条/批量写入、扫描和
测试 fixture。上游新增的 `requested_reasoning_effort` 与
`native_compaction_v2` 字段也完整保留。未发生迁移文件名冲突；上游本身存在多个
同数字前缀的迁移，runner 按完整文件名排序并按文件名记录校验和，本次未改动其
命名或内容。本地未执行 Go 构建、测试或前端构建，质量验证交由推送后的 GitHub
Actions CI。

本次合并后继续保留且复核装配的独有功能包括请求审计/拦截、视频和音频 S3
转存、Gemini 图片入口、OpenAI Realtime、签到、模型价格接口和静态 SPA 壳。
若上游后续提供其中任一等价实现，按本文件开头的规则整套切换到上游版本。

## 2026-08-25：合并上游 v0.1.183

`upstream/main` 到 `7634e3c23`（`v0.1.183`），9 个实质提交，**零冲突且与二开零重叠**
（上游改的 24 个文件与本分支改动集无交集）。内容为 OpenAI OAuth 配额耗尽 429 自动暂停、
Codex session-id 头、容量溢出时保持粘性绑定、工具调用 item ID 保持类型、Kimi 并发 403 可恢复、
Antigravity token 上限收敛、channel-monitor-v2 复合平台聚合 SQL、邮箱换绑并发守卫。

验证按 `backend-ci.yml` 逐条对齐：build、vet、`-tags=unit`（= `make test-unit`）、无 tag 全量、
`golangci-lint run ./...`（0 issues）、`-tags=integration` 与 `-tags=e2e` 编译、
前端 247 文件/1780 用例与 `vue-tsc --noEmit`，全部通过。二开功能十三项逐条核验均在。

**已知的既有 gofmt 噪声**：`internal/handler/auth_current_user_test.go` 未格式化，但**上游自己的
版本同样如此**，二开从未改过该文件——核对 gofmt 结果时可忽略，不要误当成本地引入。

## 2026-08-25：合并上游 v0.1.182

`upstream/main` 到 `aa2c4e8d1`（`v0.1.182`），14 个实质提交，**零冲突**。主要是 OpenAI
Responses Lite 的工具调用/数值精度修复、Antigravity Sonnet 路由、Anthropic 缓存 TTL 重复
计费修复、Kimi Code K3 复合路由、支付履约后刷新余额。

上游本次改的 48 个文件里有 4 个与二开重叠（`openai_images.go`、`account_test_service.go`、
`billing_service.go`、`composite_platform_test.go`），git 全部自动合并。其中前两个正是
gpt-image `response_format` 修复所在处——已逐条确认三处修复（转发 JSON 分支、转发 multipart
分支、后台测试路径）均完好；上游对 `openai_images.go` 的改动只是新增 OAuth 逐字提示词常量，
与该修复不相干。

验证按 `backend-ci.yml` 的步骤逐条对齐：`go build ./...`、`go vet`、
`go test -tags=unit ./...`（= `make test-unit`）、`go test ./...`、
`golangci-lint run ./...`（0 issues）、`-tags=integration` 与 `-tags=e2e` 编译、
前端 `vue-tsc --noEmit` 与 247 文件/1780 用例，全部通过。

**环境注意**：本机 `/tmp` 是 2.9 GB 的 tmpfs，Go 链接 `cmd/server` 时会因空间不足报
`link: mapping output file failed: no space left on device`。这不是代码问题，导出
`TMPDIR=/root/gotmp`（落在磁盘上）即可正常编译。

## 2026-08-24：合并上游 v0.1.181

`upstream/main` 到 `e2d9b823f`（`v0.1.181`）。含 4 个实质提交：Grok 改用官方 CLI user agent、
OpenAI Responses 按 item 类型清理 rejected 状态、Gemini 清洗不受支持的 tool schema 字段。
**零冲突**——上游本次改的 14 个文件里只有 `service/openai_gateway_grok_test.go` 与二开重叠，
git 自动合并成功，二开加在该文件里的两个测试
（`TestForwardGrokMedia{ImagesEdit,Video}MultipartAppliesCompositeAndAccountModelMapping`）均存活。

验证：`go build ./...` 通过、后端 `go test ./...` 全绿、gofmt 无新增问题；
[FORK_FEATURES.md](./FORK_FEATURES.md) 的二开功能逐项核验均在。

**过程记录（值得下次注意）**：合并前查上游状态时，`git fetch` / `git ls-remote` 一度持续返回
陈旧的 `03e8ab413`（GitHub git 前端副本延迟），据此误判为"无更新"；改用 GitHub API 查
`/commits/main` 才发现 main 已到更新的提交。**判断上游是否有更新时不要只信 git 一个源**，
与 API 交叉核对。另外该版本的 Release 被删除后重新发布过（`created_at` 07:16 / `published_at` 11:58），
git tag 对象未变，仅从 tag 看不出来。

## 2026-08-24：合并上游 v0.1.180

`upstream/main` 推进到 `03e8ab413`（`v0.1.180`）后整体合并，合并后本分支不再落后上游。
共 480 个文件变更，9 个文件冲突，按本文件开头的规则梯度（上游正式实现 > 本地旧二开）逐个处理。

**淘汰二开、改用上游实现**

- `service/openai_gateway_scheduling.go`：上游自己做了一版 eligibility reason 重构
  （`openAICompatibleAccountEligibilityFailureReason`，返回 `""` 表示可用），与二开此前的
  `(bool, string)` 版本重复。按规则 2 整文件取上游，并把二开独有调用点
  `service/openai_realtime.go` 的 `summarizeOpenAIRealtimeSchedPool` 适配到新 API。
  **能力损失（已知且接受）**：二开原本能把硬配额耗尽细分到
  `account_quota_exceeded_{total,daily,weekly}`，上游统一报 `not_schedulable`；
  `quota_auto_pause_<window>` 是另一套阈值自动暂停机制，不能替代。两个相关测试改为
  锁定仍然成立的准入保证（三种配额窗口耗尽都必须被拒），不再断言窗口级归因。
  核验：`git diff upstream/main -- backend/internal/service/openai_gateway_scheduling.go` 为空。
- `handler/grok_audio.go`：上游重写了 Grok Realtime（4 次重试的选号 + 握手前探测
  `OpenGrokRealtime`，代理改用 `ProxyGrokRealtimeConn`），比二开版更健壮。取上游实现，
  仅保留二开独有的利润门抑制（Realtime 按音频分钟计费，文本利润门不适用），
  并把计费调用对齐到上游的 `model` 变量。二开的 `grokRealtimeSelectionModel`
  被上游"空模型 + 能力选路"取代。

**两边独立新增、仅文本相撞，全部保留**

- `config/config.go`：二开 `VideoStorage` + 上游 `Plugins`。
- `pkg/xai/models.go`：取上游的 video-1.5 条目（注意上游把
  `DefaultImagineVideo15Model` 与 `DefaultImagineVideo15LegacyModel` 的含义对调了），
  保留二开的 `grok-voice-latest` 目录条目（上游有语音功能但未登记到模型目录）。
- `service/openai_gateway_grok_test.go`：上游新增 7 个测试 + 二开 2 个，合并保留。
- `frontend/package.json`：二开 `nanoid` 安全 pin + 上游 `dompurify` pin。
- `frontend/src/api/admin/index.ts`：二开 `requestAudit` + 上游 `plugins`。

**生成物重新生成而非手工合并**

- `cmd/server/wire_gen.go`：用 `go run github.com/google/wire/cmd/wire ./cmd/server/` 重新生成，
  同时装配二开（requestAudit / checkin / modelPricingResolver / videoStorage）与
  上游（plugins / openAIQuotaAutoReset）的 provider。
- `frontend/pnpm-lock.yaml`：取上游版后按合并的 `package.json` 执行
  `pnpm install --lockfile-only` 重新生成，两个 override 均在。

**验证**：`go build ./...`、`go vet`、后端 `go test ./...` 全绿；前端
`vue-tsc --noEmit`、`eslint`、247 个测试文件 / 1779 个用例全绿。
[FORK_FEATURES.md](./FORK_FEATURES.md) 的十项二开功能逐项核验均在。

## 2026-08-19：同步生产源码基线并加固静态 SPA 壳

生产工作树先通过只读 `fetch` 与远端 `origin/request-audit` 快进核对到
`3cb9558ff`，没有强制覆盖远端，也没有部署或编译。该基线包含 OpenAI
Realtime 的能力提示和机器可读 503 归因修复，以及上游截至当时的迁移变更。

在保留已有未提交二开差异的前提下，新增一组小范围的首屏/路由防护改动：

- 后端改用不注入请求级配置的稳定嵌入式 HTML 壳；公开设置由前端通过现有
  `/api/v1/settings/public` 请求加载，首屏最多等待 2.5 秒，故障时仍可挂载。
- HTML 壳增加稳定内容 ETag 和 60 秒 `must-revalidate` 缓存；版本化静态
  资源继续使用长期 immutable 缓存。
- SPA fallback 限定为 `GET`/`HEAD`。页面路径的写请求不再被返回 `200
  index.html`，而是继续进入正常 Gin 路由，避免伪造成功响应并减少无效源站工作。
- 增加后端定向测试覆盖壳缓存、ETag、运行时配置不注入和写方法边界。
- 2026-08-20 复核生产响应时发现，HTML 虽已不含内联 nonce，通用 CSP
  中间件仍会在响应头生成请求级 nonce。静态壳发送前现会移除这一个无用途的
  nonce source，同时保留其余 CSP 来源与安全指令；新增测试锁定该行为。该补丁
  仅进入源码/CI 流程，镜像更新并验证前不得扩大 Cloudflare SPA 缓存。

涉及文件：

```text
backend/internal/server/router.go
backend/internal/web/embed_off.go
backend/internal/web/embed_on.go
backend/internal/web/embed_test.go
backend/internal/web/static_cache.go
backend/internal/web/static_cache_test.go
frontend/src/main.ts
```

验证边界：本机仅执行 `git diff --check`；当前生产机没有 Go 工具链和前端
依赖，且按约定不得在生产机编译或构建 Docker 镜像。提交推送后由 GitHub
Actions 完成后端/前端检查和镜像构建；部署仍需低峰期单独确认，不得重建数据库、
删除数据卷、重启现有生产服务或执行 Cloudflare 写操作。

### 当前仍需维护的独有二开（2026-08-19 更新）

完整清单见 [FORK_FEATURES.md](./FORK_FEATURES.md)，含每项功能的入口、接口、配置、文件清单、测试和合并冲突高发点。概览：

- 请求审计：按用户、分组和保留期记录并查询网关请求/响应。
- 请求内容拦截：命中配置规则后返回本地模拟响应，不请求上游模型。
- 管理统计自定义日期区间：订单支付概览和账号使用统计支持开始、结束日期。
- Grok 视频对象存储：完成后流式转存到独立 S3 目标，并返回预签名链接。
- 公开设置性能优化：进程内短缓存、精简首屏载荷、版本化 Logo 和法律正文按需加载。
- Gemini 图片兼容：Gemini 图片模型可复用 OpenAI Images/异步任务入口，并接入现有对象存储转存链路。
- 自定义菜单打开方式：每个菜单项可选 iframe 嵌入、当前标签页跳转或新标签页打开。
- 每日签到（活动）：每天一次随机余额奖励，金额区间与人机验证可配；已另切 `feat/daily-checkin` 作为上游 PR 分支。
- OpenAI Realtime 语音网关：`/v1/realtime` 平台分流与 WS 直通、逐回合 token 计费、audio 计费维度、分组开关与账号能力、语音型号入默认模型表、账号 Realtime 连通性测试。
- `request-audit` 分支镜像构建与独立镜像标签。

已由上游接管、不再作为本分支二开维护的功能：按响应模型计费、数据库备份与对象存储（均于 2026-08-12 切换）、订阅额度滚动窗口（上游自行实现按自然日对齐的版本）。它们的历史记录已从本文件删除，避免与现状冲突；再次遇到相关需求时直接使用上游实现。后续若上游接管上述剩余功能，也按本节规则删除对应二开与记录。

## 向上游提 PR 的基线校准（提 PR 前必读）

上游作者反馈：上一次 PR 因为**没有校准基线**，合并起来很费劲。本节是为避免重演而定的固定流程。

根因是本分支的功能提交长在 fork 的历史上，而 fork 的基线往往落后上游若干提交，且相邻代码里混着别的二开。直接把功能分支或 cherry-pick 结果推给上游，会同时带上三类污染：过期的编号与行号、别的二开代码、以及含 fork 依赖的生成文件。

### 固定流程

```bash
git fetch upstream
git branch feat/<功能名> upstream/main          # 必须从上游最新切，不是从 request-audit
git worktree add /tmp/<功能名>-pr feat/<功能名>  # 独立工作树，不干扰主分支
cd /tmp/<功能名>-pr
git cherry-pick -x <功能提交...>                # 逐个挑，只挑该功能的提交
```

冲突逐个解完后，**在 PR 分支上重新执行**（不要沿用主分支的结果）：

```bash
cd backend && go generate ./cmd/server   # wire_gen.go 必须在干净基线重新生成
go build ./... && go vet ./... && go test -tags unit ./...
cd ../frontend && npx vue-tsc --noEmit && npx vitest run
```

### 三个必查项

每次都要查，因为它们不会以冲突的形式暴露出来：

1. **迁移编号是否与上游撞车**。上游在我们不知情时也在加迁移。`ls backend/migrations/*.sql | sort -t_ -k1 -n | tail -5` 对一眼，重号会让迁移 runner 的 checksum 校验直接失败。
2. **`cmd/server/wire_gen.go` 是否混入 fork 私有依赖**。这是生成文件，cherry-pick 会把请求审计、视频存储等注入一起带过去。必须 `git checkout HEAD -- ` 还原后重新 `go generate`。
3. **冲突块里是否裹着别的二开**。git 无法区分「本功能的代码」与「紧邻的其它二开代码」，自动合并常把后者一起并进来。解完所有冲突后全库扫一遍：

```bash
grep -rn "^<<<<<<< \|^>>>>>>> \|^=======$" --include="*.go" --include="*.ts" --include="*.vue" backend/ frontend/src/
for f in $(git diff --name-only upstream/main..HEAD); do
  grep -l "request_audit\|request_intercept\|video_storage\|VideoStorage" "$f" 2>/dev/null
done
git diff --name-only upstream/main..HEAD | grep -i "FORK_FEATURES"   # fork 私有文档不进 PR
```

### 时效性

上游推进很快（2026-08-15 当天就多了 8 个提交）。PR 分支切出后若隔了一段时间才提，**提交前重新 rebase 到 upstream/main 并完整重跑一遍验证**，否则等于又回到了「基线没校准」的状态。

## 2026-08-19：OpenAI Realtime 语音网关与语音运营工具

两轮特性分支，均按「本机不构建」约定在 GitHub Actions 完成 ent codegen / 构建 / 测试后合入 `request-audit`：

- `feat/openai-realtime-voice` → 合并 `84519d1f6`：`GET /v1/realtime` 按分组平台分流（grok 沿用上游按分钟计费不动，openai 新增 WS 直通）、`groups.allow_realtime` 开关（迁移 `227`，含鉴权缓存投影与 `GetByKeyForAuth` 列投影）、账号 `realtime` 能力（apikey-only 显式勾选）、audio token 计费维度全链路（迁移 `228`，usage_logs 追加式列序 + 守护测试适配 63 列）、逐回合 `response.done` 落账（`request_id=openai_realtime:<response.id>`）、价格表补 `gpt-realtime-2.1`、新增 `.github/workflows/entgen.yml`（CI 生成 ent 代码并以 `[skip ci]` 回推）。
- `feat/realtime-admin-tooling` → 合并 `64db9a319`：语音型号进默认模型表（openai：`gpt-realtime` / `-2.1` / `-mini`；xai：`grok-voice-latest`。只加分组候选不够——`/v1/models` 自定义清单的兜底 source 来自 `DefaultModels`，不在表内会被过滤）、OpenAI 账号「实时语音 Realtime」测试模式（对照既有 Grok realtime 探测：`session.created` 判可用、`error` 事件判失败、零 token 消耗）。

功能详情、文件清单与冲突高发点见 [FORK_FEATURES.md](./FORK_FEATURES.md) 第 11 节。对接方 Pig Studio 工作台语音页同步上线（其仓库 main：`7f4ad7e` 语音功能、`fc6324e` 裸端口 WS 直连逃生口），网关接口契约双侧钉死并有测试锁定。

**过程中发现的既有问题（与本功能无关，待单独处理）**：`TestGroupUsageRollupTrigger*` 两个集成测试在东八区凌晨 0–8 点窗口（UTC 16–24）必然失败——rollup 触发器在「上海已过午夜而 UTC 未过」时不推进水位；此前 CI 均在白天时段运行故从未暴露，同一提交出窗口重跑即绿。

## 2026-08-15：合并上游 v0.1.177

本次上游基线为 `baeac1f3d`（`v0.1.177`），共 17 个提交、76 个文件。**自动合并无冲突。**

上游主要内容：分组用量日汇总（新增迁移 `222`、`223`）、Codex turn-state 中继与指纹收敛改为 opt-in、原生/旧版 compaction 路由分离、Grok 长上下文与媒体兜底修复、Go 版本升至 1.26.6。

与二开重叠的文件只有 7 个：`backend/go.mod`、`config/config.go`、`handler/openai_gateway_handler.go`、`service/openai_gateway_service.go`、`frontend/pnpm-lock.yaml`、`i18n/locales/{zh,en}/admin/overview.ts`。其中 `openai_gateway_handler.go` 是二开侵入最深的文件（请求审计埋点与请求拦截判断都在其中），合并后逐条核对了调用顺序：审计捕获 → 安全审计 → 拦截判断，与合并前一致。

**迁移编号撞车已处理**：上游新增的 `222_group_usage_daily_rollups.sql` 与本地 `222_user_checkin_records.sql` 同号。迁移 runner 按文件名排序执行、按文件名去重，两者并存不会冲突，但编号语义已乱，故把本地这条改名为 `224_user_checkin_records.sql`（与 PR 分支 `feat/daily-checkin` 一致）。

> **升级注意**：已部署过旧版本的实例，`schema_migrations` 里记录的是 `222_user_checkin_records.sql`；改名后 runner 会把 `224_...` 当作新迁移**再执行一次**。该迁移全部使用 `CREATE TABLE IF NOT EXISTS` / `CREATE UNIQUE INDEX IF NOT EXISTS`，重跑无副作用，只会在 `schema_migrations` 多留一行记录。签到数据不受影响。

**上游遗漏，已在本分支修正**：v0.1.177 把 `backend/go.mod` 升到 1.26.6，也改了四处 workflow 的 `go version | grep -q` 断言，**但三个 Dockerfile 仍是 `golang:1.26.5-alpine`**。官方 golang 镜像带 `GOTOOLCHAIN=local`，不会自动下载更高版本工具链，于是镜像构建在 `go mod download` 直接失败：

```
go: go.mod requires go >= 1.26.6 (running go 1.26.5; GOTOOLCHAIN=local)
```

本分支已把根 `Dockerfile`、`deploy/Dockerfile`、`backend/Dockerfile` 一并升到 `golang:1.26.6-alpine`。这是上游自身的缺陷（上游镜像构建同样会失败），与二开无关；若上游后续自行修复，合并时以上游为准即可。

二开功能核验（合并后逐项确认埋点仍在）：请求审计 20 处、请求拦截 138 处、视频转存 21 处、Gemini 图片 6 处、签到 17 处；二开独有文件全部存在；中英文签到文案键集完全一致（各 13 个）。

验证：后端 `go build ./...`、`go vet ./...`、`go test -tags unit ./...` 全量通过；前端 typecheck 通过、构建通过、224 个测试文件 1560 个测试全绿（较合并前多 2 个，为上游新增）。

## 2026-08-15：签到功能的上游 PR 分支与基线校准

签到功能已在本分支自用（提交 `2b0e35654`、`fbe88960e`）。为将来提 PR，另按上节流程切了一个只含签到的干净分支，**当前仅推送到 `origin`，尚未向上游提 PR**——先自用观察一段时间。

| 项 | 值 |
|---|---|
| PR 分支 | `feat/daily-checkin`（已推送 `origin`） |
| 切出基线 | `c204d33b0`（上游 main，`v0.1.176-9`） |
| 内容 | 2 个提交、38 个文件、+1567/-16，只含签到 |
| 验证 | 后端 build/vet/9 包 unit 测试全绿；前端 typecheck 通过、1547 测试全绿 |

前端测试数比本分支少 11 个，是 fork 私有功能的测试不在该分支内，属预期。

本次校准实际拦下三个问题，都不会以冲突形式暴露：

1. **迁移重号**：原用 `222`，但上游已有 `222_group_usage_daily_rollups.sql` 与 `223_group_usage_rollup_timezone.sql`，PR 分支改为 `224_user_checkin_records.sql`。**本分支仍是 `222`**，两边独立，合并上游时需注意本地 222 与上游 222 并存（迁移 runner 按文件名去重，不同名不冲突，但编号语义已错位，建议下次合并上游时把本地这条改名）。
2. **`wire_gen.go` 混入 5 处 fork 私有依赖**（请求审计、视频存储），已在干净基线重新生成。
3. **冲突块裹着其它二开**：`SettingsView.vue` 丢弃 216 行（请求审计 + 请求拦截两张卡片）、`domain_constants.go` 丢弃 12 个 fork setting key、`setting_parse.go` 丢弃 61 行 fork 私有辅助函数。

## 2026-08-13：清理根目录一次性中文文档

根目录三份一次性产出的中文文档全部删除，仓库文档收敛为「上游文档 + `docs/` 下两份二开文档」。三份都只在 `849ee52b6` 存在过，未被任何代码或配置引用，删除不影响构建与部署。

| 文档 | 删除提交 | 删除理由 |
|---|---|---|
| `CLOUDFLARE_PROTECTION_PLAN_CN.md` | `4c30d2b93` | 被同批的源码审计取代，且自身有两处会导致真实故障的错误：支付回调 SKIP 只覆盖 `/api/v1/payment/public/*`（浏览器 XHR），漏掉真正的服务器回调 `/api/v1/payment/webhook/*`；通配 `/api/*` 的 bypass-cache 会打死刻意标 `immutable` 的版本化公开设置资源。 |
| `SUB2API_CF_PROTECTION_AUDIT_CN.md` | 本次 | 一次性审计产出，Cloudflare 规则未执行。删除前已在 `1af6d8532` 完成全量复核（128 条引用中 99 条命中、27 条行号漂移、2 条失效），需要时取回的是已修订版本。 |
| `CLAUDE_CODE_OAUTH_GATEWAY_SPEC_CN.md` | 本次 | 未落地的外部项目任务书，本仓库无对应实现，其推荐目录结构一个都不存在；基线落后约 1300 个提交，行号锚点约半数失效。 |

取回方式：

```bash
git log --oneline --diff-filter=D -- '*_CN.md'          # 找到删除提交
git show <删除提交>^:SUB2API_CF_PROTECTION_AUDIT_CN.md   # 查看内容
git checkout <删除提交>^ -- SUB2API_CF_PROTECTION_AUDIT_CN.md  # 恢复文件
```

Cloudflare 防护的两份文档合计包含：完整路由矩阵、九条经复核仍成立的防护结论、十余条 CF 规则草案、源站 ufw 锁死脚本与 Caddy 真实 IP 配置。若后续真要落地 CF 防护，应从 `1af6d8532` 取回审计文档而不是重写。

## 2026-08-13：同步 main 至上游并重建二开清单

- `main` 分支直接同步为上游 `fbfdcef81`（原 `main` 停留在 v0.1.139 基线，含若干已被 `request-audit` 取代的本地 CI 提交）。同步前的旧 `main` 保留在标签 `backup/main-before-upstream-sync-20260813`。`origin/main` 未推送，如需远端也镜像上游需自行 force push。
- 以 `git diff upstream/main...request-audit` 全量核对二开差异（123 个文件，+18649/-137），逐项写入 [FORK_FEATURES.md](./FORK_FEATURES.md)。
- 核对发现并删除两节过期记录：订阅额度滚动窗口的生产代码已与上游一致（仅剩测试侧残留），备份失败闭环二开已由上游实现取代。
- `request-audit` 当前落后上游 4 个提交（`fd82dfd52`、`e29b93a1f`、`e215c98c2`、`fbfdcef81`，Grok 长上下文与媒体兜底修复），尚未合并。

## 2026-08-13：Gemini 图片模型接入 Images 与对象存储链路

本次功能提交为 `eb3a6bf40`。

### 背景与功能

Gemini 平台分组此前调用 `/v1/images/generations` 或 `/v1/images/edits` 会返回不支持，必须直接使用 `/v1beta` `generateContent`，图片通常以内联 Base64 返回，也无法复用现有图片对象存储转存能力。

本次增加 OpenAI Images 与 Gemini `generateContent` 之间的请求/响应适配，使 Gemini 图片模型能够使用已有同步及异步图片入口：

- 支持 Gemini 平台分组调用 `/v1/images/generations` 和 `/v1/images/edits`。
- 将 prompt、输入图片、尺寸档位和宽高比转换为 Gemini 图片请求；将 Gemini 内联图片转换回 OpenAI Images 响应结构。
- Gemini 异步图片任务复用已有任务状态、访问控制、安全审计、计费和对象存储上传链路。
- 对象存储启用时，生成结果可转存到 S3 兼容存储并返回预签名地址；未启用对象存储时，异步入口仍按原安全策略保持关闭。
- 空模型在异步提交阶段直接拒绝，避免创建必然失败的后台任务。

### 兼容性与数据影响

- 不改变 OpenAI、Grok 图片请求行为。
- 不改变 Gemini 原有 `/v1beta/*` 与 `/v1/chat/completions` 行为。
- 不修改支付、余额、模型计价配置或既有请求数据。
- 不新增 SQL、Ent Schema 或数据库迁移，不要求重建 PostgreSQL、Redis 或数据卷。
- 本次涉及 8 个后端文件，新增约 786 行、删除 1 行，其中包含适配器、handler、路由及定向测试。

### 验证与发布

提交 `eb3a6bf40` 的 GitHub CI 已通过 golangci-lint、前端检查、后端单元测试、集成测试及部署脚本检查；Security Scan 和 Docker 镜像构建也已通过。

生产升级仍必须仅更新 `sub2api`，不得联动重建数据库或 Redis。升级会重建应用容器并中断当前 SSE/WebSocket，需在低峰期经明确确认后执行。

## 2026-08-13：公开设置缓存与首屏载荷优化

本次功能提交为 `7520fa95a`、`b86f5243c`，兼容性修复提交为 `6e8e76717`。

### 背景与功能

旧 `/api/v1/settings/public` 包含 Base64 Logo 和完整法律协议正文，当前生产数据约 145.6 KiB。登录、注册等首屏只需少量展示和功能开关字段，却会下载全部内容，并可能重复触发公开设置的数据库读取。

本次调整包括：

- 为公开设置读取增加 5 秒进程内缓存、并发请求合并、3 秒数据库读取超时及设置更新主动失效。
- 新增 `/api/v1/settings/public/compact`，保留首屏需要的配置，将可转换的内联 Logo 和法律正文替换为版本化资源引用。
- 新增 `/api/v1/settings/public/logo/:revision` 和 `/api/v1/settings/public/legal/:revision/:document_id`，供前端按需加载并支持长期不可变缓存。
- 登录、注册和法律协议页面改用精简设置及按需资源。
- 不支持安全转换的内联 Logo 格式继续保留原值，避免配置特殊格式后出现 404。

### 兼容性与数据影响

- 旧 `/api/v1/settings/public` 保持完整响应，旧客户端无需同步升级。
- 不修改设置值、支付回调、模型网关、计费或用户数据。
- 不新增 SQL、Ent Schema 或数据库迁移，不要求重建 PostgreSQL、Redis 或数据卷。
- 首屏载荷按当前生产数据估算由约 145.6 KiB 降至约 5.5 KiB，约减少 96.2%。
- 载荷优化的两个提交合计涉及 8 个唯一文件，新增 278 行、删除 9 行；缓存提交独立保留定向单元与 race 测试。

### 验证与发布

提交 `7520fa95a`、`b86f5243c` 和 `6e8e76717` 均已通过对应 GitHub CI、集成测试、安全扫描和 Docker 构建。旧接口兼容、精简载荷大小、Logo 内容、法律正文及 HTML 注入场景另由受保护发布检查脚本覆盖。

生产部署后才能为上述新版本化路径启用 Cloudflare 缓存规则；部署前缓存工具的 preflight 必须因新端点尚未返回 200 而停止，不得提前修改线上缓存策略。

## 2026-08-13：合并上游 v0.1.176

本次上游基线为 `0e82efe48`（`v0.1.176`）。

- 采用上游 Grok 4.6、JWT 订阅档位、模型级配额封禁、未知文本模型计价回退和实时用量快照实现。
- 采用上游分组逐模型定价、长上下文定价开关、渠道模型名规范化与分组平台变更后的缓存失效实现。
- 采用上游 `/x_search`、Chat/Responses 搜索兼容、Responses 能力探测和 Realtime 音频计费修复。
- 采用上游多实例定时备份 leader lock；手动备份行为不变。
- 唯一文本冲突为 `backend/cmd/server/wire_gen.go`。冲突处理同时保留上游 `channelService`、备份 leader lock，以及本分支独有的请求审计和独立视频对象存储依赖注入。
- 请求审计、请求拦截、统计日期范围和独立视频对象存储在上游仍无等价功能，因此继续保留。

本次新增数据库迁移 `221_group_model_pricing.sql`，为 `groups` 增加 `long_context_pricing_enabled` 和 `model_pricing`。迁移不删除已有业务数据。

## 2026-08-12：合并上游 v0.1.175，并由上游接管重复功能

本次合并提交为 `72caa2fc6`，上游基线为 `5935e674a`（`v0.1.175`）。

- 按实际响应模型计费已由上游正式合入，并增加确定性价格识别、冲突回退、零价保护、渠道价格边界和媒体用量保护；本地旧实现及其后续 CI 修补全部由上游版本覆盖。
- 数据库备份/对象存储已采用上游大文件分卷上传、恢复和失败清理实现；本地旧的单文件上传与失败提示二开不再保留。
- 请求审计、请求拦截和统计日期范围等上游尚未提供的二开继续保留。
- “Grok 视频完成后转存 S3”是新的独立能力，开发时复用上游对象存储配置，但不得恢复已淘汰的旧备份实现。

相关验证：

```bash
go test -p=1 -tags=unit ./internal/service -run 'ResponseModelBilling|Backup' -count=1
go test -p=1 -tags=unit ./internal/repository -run 'Backup' -count=1
pnpm --dir frontend exec vitest run \
  src/views/admin/__tests__/BackupView.spec.ts \
  src/views/admin/__tests__/UsageView.spec.ts \
  src/components/admin/usage/__tests__/UsageTable.spec.ts \
  --maxWorkers=1 --minWorkers=1
```

## 2026-07-01：二开增加订单和账号统计时间范围筛选

### 背景

管理端订单支付概览和账号使用统计原来主要按固定近 30 天范围查看数据。运营排查对账、活动周期复盘或单个账号异常用量分析时，需要按任意开始日期和结束日期重新统计金额和使用数据。

本次调整保持最小改动，只扩展已有统计接口的查询参数和管理端筛选控件，不新增数据表，不改变已有订单、账号、用户、余额或用量日志数据。

### 功能入口

- 管理端 `订单管理 -> 支付概览`：新增时间范围选择器，可选择今日、昨日、近 7 天、近 14 天、近 30 天、本月、上月或手动选择开始日期和结束日期。
- 管理端 `账号管理 -> 账号操作 -> 使用统计`：新增时间范围选择器，可按所选范围查看该账号的费用、请求数、Token、模型分布、Endpoint 分布和趋势图。

### 调整

- `GET /api/v1/admin/payment/dashboard` 增加可选 `start_date` 和 `end_date` 查询参数，格式为 `YYYY-MM-DD`。
- 支付概览接口传入 `start_date` 或 `end_date` 时，按 `paid_at >= start_date` 且 `paid_at < end_date + 1 天` 统计已支付、充值中和已完成订单。
- 支付概览保留原 `days` 参数兼容旧调用；未传自定义日期时仍按原逻辑统计固定天数。
- `GET /api/v1/admin/accounts/:id/stats` 增加可选 `start_date` 和 `end_date` 查询参数，格式为 `YYYY-MM-DD`。
- 账号统计接口传入自定义日期时，复用已有 `GetAccountUsageStats(accountID, startTime, endTime)` 统计能力，按用量日志 `created_at` 过滤。
- 前端复用现有 `DateRangePicker` 组件，不新增第三方依赖。
- 前端默认范围为当天，进入页面或打开弹窗时优先展示当日支付金额和当日账号使用数据。

### 数据影响

本次改动只增加只读统计筛选能力，不执行迁移，不新增表，不修改已有业务数据。统计结果会随选择的时间范围变化，但底层订单、账号、用户、API Key、余额和用量日志保持不变。

支付概览的待支付订单数仍统计当前全部待支付订单，不受时间范围限制。该指标表示当前待处理状态，而不是历史区间金额统计。

### 影响范围

- 影响管理端 `admin/orders/dashboard` 页面展示和对应支付概览接口。
- 影响管理端账号使用统计弹窗和对应账号统计接口。
- 不影响用户端用量统计、订单列表筛选、支付回调、余额充值、请求审计和请求内容拦截。
- 不影响 `main`、`cc`、`gy` 分支，除非后续主动合并本二开改动。

### 验证

已执行以下验证：

```bash
git diff --check
cd backend && go test ./internal/handler/admin ./internal/service -run 'Test.*(Payment|Account|Stats)' -count=1
CI=true COREPACK_ENABLE_DOWNLOAD_PROMPT=0 corepack pnpm@9.15.9 --dir frontend run build
```

前端构建存在项目既有的 Vite chunk 和动态/静态混合导入 warning，但构建已成功完成。

## 2026-06-29：request-audit 分支增加请求审计与请求拦截二开

### 背景

`request-audit` 分支用于承载请求审计和请求内容拦截这类改动较大的二开能力。该分支与 `main`、`cc`、`gy` 分支保持独立镜像标签，便于线上按功能分支部署和回滚。

请求审计用于排查异常请求。请求拦截用于在命中特定内容后直接返回本地模拟响应，避免继续请求上游模型。

### 功能入口

- 管理端 `系统设置 -> 功能开关 -> 请求审计`：开启请求和响应内容记录，配置保留时长、用户范围和分组范围。
- 管理端 `系统设置 -> 功能开关 -> 请求内容拦截`：开启本地拦截，配置生效分组和完整匹配规则。
- 管理端 `用量统计 -> 请求审计`：在请求审计开启后显示审计标签页，可查看请求体、响应体、状态码、耗时、账号、用户和 API Key。

请求内容拦截已经放在“功能开关”页面内，不再作为新的一级菜单展示。

### 调整

- 新增 `request_audit_logs` 表，记录网关请求的请求体、响应体、平台、模型、Endpoint、状态码、耗时、用户、API Key、账号、分组和 `request_id`。
- 请求体和响应体最多保存 64 KiB，避免单条日志无限增大。
- 请求审计默认关闭。范围为空表示不限用户或分组；同时配置用户范围和分组范围时取交集。
- 新增请求审计管理接口：`GET /api/v1/admin/request-audit-logs`、`GET /api/v1/admin/request-audit-logs/:id`、`POST /api/v1/admin/request-audit-logs/cleanup`。
- 新增请求内容拦截配置，支持多个分组和多条完整匹配规则。
- 请求内容拦截覆盖 OpenAI Chat Completions、Anthropic Messages 和 OpenAI Responses 入口，支持普通响应和流式响应。
- 命中请求拦截后，后端返回本地模拟响应，不再请求上游模型；如果请求审计同时开启，审计记录会标记 `is_mocked = true`。
- 请求拦截内置算术题和 Python `print(... + str(...))` 输出识别，完整匹配规则仍按配置文本精确匹配。
- GitHub Actions 增加 `request-audit` 分支镜像构建，分支推送后生成 `<DOCKER_HUB_USERNAME>/sub2api:request-audit`、`<DOCKER_HUB_USERNAME>/sub2api:request-audit-<commit>` 和 `<DOCKER_HUB_USERNAME>/sub2api:request-audit-build-<timestamp>`。

### 配置字段

| 字段 | 说明 |
|------|------|
| `request_audit_enabled` | 是否启用请求审计。默认 `false`。 |
| `request_audit_retention_hours` | 审计日志保留时长，单位小时。`0` 表示不自动清理。 |
| `request_audit_user_scope` | 请求审计用户范围，JSON 数组。空数组表示不限用户。 |
| `request_audit_group_scope` | 请求审计分组范围，JSON 数组。空数组表示不限分组。 |
| `request_intercept_enabled` | 是否启用请求内容拦截。默认 `false`。 |
| `request_intercept_rules` | 完整匹配规则，JSON 数组。每条规则包含 `match_content` 和 `response_content`。 |
| `request_intercept_keywords` | 旧版关键词字段，仅保留兼容；当前前端保存为空。 |
| `request_intercept_response` | 旧版固定响应字段，仅保留兼容；当前前端保存为空。 |
| `request_intercept_group_scope` | 请求拦截生效分组范围，JSON 数组。空数组表示不拦截任何请求。 |
| `request_intercept_group_id` | 旧版单分组字段，仅用于兼容历史配置。 |

### 部署方式

`request-audit` 分支使用独立镜像标签。Docker Hub 用户名由 GitHub Secret `DOCKER_HUB_USERNAME` 决定；当前部署使用 `llpig` 时，镜像为 `llpig/sub2api:request-audit`。

`docker-compose.yml`：

```yaml
sub2api:
  image: llpig/sub2api:request-audit
  container_name: sub2api
  restart: unless-stopped
  mem_limit: 5g
```

更新线上容器时，先确认 compose 文件中的镜像标签已经切到 `request-audit`，再拉取并重建容器：

```bash
docker compose pull sub2api
docker compose up -d sub2api
```

### 数据影响

该二开会新增 `request_audit_logs` 表和若干 `settings` 配置项，不会修改用户、分组、账号、API Key、余额或用量日志中的既有业务数据。

开启请求审计后，系统会保存请求体和响应体片段。请求内容可能包含敏感信息，生产环境应只对必要用户或分组开启，并配置保留时长或定期手动清理。

### 已知范围

- 请求拦截只覆盖 OpenAI Chat Completions、Anthropic Messages 和 OpenAI Responses 相关 HTTP 入口。
- 请求拦截不覆盖 Gemini、Images、WebSocket 或其它非上述协议入口。
- 未选择拦截分组时，即使总开关开启，也不会拦截任何请求。
- 请求审计关闭时，不会记录请求体和响应体，也不会在用量统计中显示请求审计标签页。

### 上游合并维护

上游拆分设置模块后，请求拦截配置必须在以下链路中同时保留，不能只保留网关拦截实现：

- `backend/internal/handler/admin/setting_handler.go`：管理端设置读取响应。
- `backend/internal/handler/admin/setting_handler_update.go`：更新请求、设置组装和更新响应。
- `backend/internal/service/setting_parse.go`：默认值和数据库读取解析。
- `backend/internal/service/setting_update.go`：数据库写入。

回归测试 `TestSettingHandler_UpdateSettings_RoundTripsRequestInterceptSettings` 覆盖非空规则和多分组的保存、持久化与回读；合并上游设置模块重构时必须保留该测试。

### 建议验证

上线前建议至少验证以下路径：

```bash
go test ./internal/handler -run 'TestEvaluateRequestInterceptMarksAuditMocked|Test.*Intercept|Test.*Audit' -count=1
go test ./internal/service ./internal/handler ./internal/server/routes
go test ./...
CI=true COREPACK_ENABLE_DOWNLOAD_PROMPT=0 corepack pnpm@9.15.9 --dir frontend run build
git diff --check
```

> 2026-05-10「订阅套餐额度窗口改为滚动周期」与 2026-05-19「合并上游 v0.1.127 并完善备份失败闭环」两节已于 2026-08-13 删除：对应二开分别被上游自行实现的按自然日对齐窗口和上游备份/对象存储实现取代，本地已无等价代码，保留记录会与现状冲突。
