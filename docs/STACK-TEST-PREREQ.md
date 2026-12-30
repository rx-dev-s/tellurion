---
status: active
last-verified: 2026-11-12
verified-by: 2026-11-12 综合测试前起栈验收——用当前 HEAD（`87cc583`）构建 `tellurion-core:head`，以隔离卷 `tellurion-next_next-pgdata` + 独立容器 `tellurion-next-pg-1` 起 `--profile full` 完整栈（9 容器全 healthy，宿主部署库 `tellurion` 未触碰）。逐服务 `/health` 与 `/readyz` 实测；新库 `core_schema_migrations` 首启 85 行、三次启动 `max(applied_at)` 不变（零重放）；执行面 6 条与读面 5 条端点逐个实测（见 §5）。覆盖层落在 `deploy/compose/isolated-test.override.yml`，一键重建命令见 §2。2026-11-12 追补：ai-service 必须用 agent HEAD 重建（旧镜像早于 `787f9ff`，上游 `/api/explore/review/pending` 404 会让 core 聚合退化为 `unavailable`）；重建后上游 200、core `/api/review/pending` 转 `available`，§2 已固化「重建全部服务镜像」与陈旧镜像自检。**2026-12-18 静态刷新（Round A 起栈准备，未实跑：构建沙箱无 Docker / 无 PG）**：覆盖层默认启用 risk 快照（`RISK_SERVICE_RESOLVE_ENABLED=true` + service token 透传）与 `ENGINE_AUTHORITY_PHASE=k3_after`；镜像构建补 `BUILD_COMMIT`（`/healthz.commit` 自报）；迁移账本按当前代码重算为 **159 条**（迁移编号已到 091，账本按语句计数）；新增确定性夹具 `deploy/seed/isolated-smoke.sql` 与 §4.7 / §5.3 / §5.4 的两条冒烟判据。前一次实测（2026-11-12）的 85 行是历史读数，不是当前预期。**2026-12-18 隔离栈 smoke 与 B-2 实测收口（QA 宿主，tellurion `435422e`，compose 项目 `tellurion-qa-435422e`，独立卷；本仓沙箱无 Docker，只做静态核对与文档/夹具修正）**：① 覆盖层为 analysis-service / worker 钉 `STRATEGY_ASSET_RESOLVE_URL=http://strategy:8090`（原生 Linux 宿主不再依赖不可解析的 `host.docker.internal`）；② `quant.run_provenance` 在默认 `event_kernel` / `k3_after` 下 0 行是设计（身份记 `quant.reference_runs`），`/provenance` 的 404 `job_not_found` 语义已写清；③ §5.4 手工单改为 `350,000 股 @10` + 必填 `decision_id`（过权重前置门并触发 `participation_cap=0.005` 裁剪 → `328,718→328,700`）；④ 夹具 `volume` 调为 `65,743,697`，期望值可由夹具推出；⑤ `/readyz` 四项检查与黑名单 `not_enabled` / `tradability_check: not_configured` 按实测口径改写。**2026-12-18 夹具 PIT 修复（隔离栈 `f4f83c0` 复跑暴露）**：`deploy/seed/isolated-smoke.sql` 写 `market.ohlcv_daily_qfq` 时缺 `visible_at`（237 行全 NULL），data-service 读面按 PIT 丢弃全部行，导致 `/datasets/resolve` 500 → `POST /api/backtest` 500；夹具已为日线补 `visible_at = trade_date 当日 15:00 Asia/Shanghai`（`ON CONFLICT DO UPDATE` 同步刷新），并给 A 集的 `market.stock_sector_map` 补 `visible_at = anchor-150d 00:00 Asia/Shanghai`；交易日历 / 标的非 A 集无该列。§5.3 步骤 3 待修复合入后由用户复跑。**2026-12-18 TE-X1-02 第二态回环配方（本机无 Docker/PG，未实跑）**：新增 §4.8（宿主机 `./cmd/analysis` 回环二进制启动、Linux/macOS 与 PowerShell env、端口/容器冲突处理、503/200/401/403 矩阵与 curl、全闸栈与 viewer token 取法）与 `deploy/scripts/second-state-smoke.sh`（逐条 PASS/FAIL/BLOCKED + 真实退出码，缺 token/服务非零，不记 pass）；不改 auth 实现；TE-X1-02 重开条件已具备，仍待用户实跑，不记为通过。
---

# 起栈与测试前提

本文件是**综合测试的唯一施工前提**：照着 §2 起栈，按 §5 的表打端点即可，不需要再读 compose 注释。

## 1. 当前可用栈（2026-11-12 实测，正在运行）

- 镜像：`tellurion-core:head`，由当前 HEAD `87cc583` + `Dockerfile.service` 本地构建（image ID `e662461b8ce1`）。
- Compose 项目名：`tellurion-next`（与旧栈 `tellurion` 隔离，容器名前缀 `tellurion-next-`）。
- 数据库：**容器内独立 PG**（`postgres:16-alpine`，库名 `tellurion`，卷 `tellurion-next_next-pgdata`，宿主仅回环发布 `127.0.0.1:15432`）。**不是**宿主部署库。

| 服务 | 容器 | 宿主端口 | 健康路由实测 |
|---|---|---|---|
| analysis-service | `tellurion-next-analysis-service-1` | 8085 | `/healthz` 200；`/readyz` 200（checks 现为四项：`database` / `schema` / `sandbox_pit_audit` / `universe_listing`，见 §5.3；2026-11-12 历史实测时只有前两项） |
| data-service | `tellurion-next-data-service-1` | 8081 | `/healthz` 200；`/readyz` 200 `{"store":"postgres"}` |
| ai-service | `tellurion-next-ai-service-1` | 8086 | `/health` 200；`/readyz` 200 |
| risk | `tellurion-next-risk-1` | 8089 | `/healthz` 200；`/readyz` 200 |
| strategy | `tellurion-next-strategy-1` | 8090 | `/healthz` 200；`/readyz` 200 `{"store":"postgres"}` |
| analytics | `tellurion-next-analytics-1` | 8087 | `/healthz` 200；`/readyz` 200 `{"store":"postgres"}` |
| orchestration | `tellurion-next-orchestration-1` | 8088 | `/healthz` 200；`/readyz` 200 `{"store":"postgres"}` |
| broker | `tellurion-next-broker-1` | 8091 | `/healthz` 200；`/readyz` **404（按设计无此路由，G4 裁决）** |
| pg（仅测试库） | `tellurion-next-pg-1` | 15432 | `pg_isready` healthy |

## 2. 一键重建 / 一键起栈

```bash
# ① 重建 core 镜像（每次都做；tag 固定 tellurion-core:head）
#    BUILD_COMMIT 必传：它同时钉住 run 身份里的 engine_version 与 /healthz.commit。
#    不传时 engine_version 退化 devel、/healthz.commit 恒 "unknown"，devkit 的
#    e2e-runner 拿 /healthz 与基线对拍会永远不成立。
docker build -f Dockerfile.service --build-arg BUILD_COMMIT=$(git rev-parse HEAD) \
    -t tellurion-core:head .
#    起栈后自证：curl -s http://127.0.0.1:8085/healthz | jq -r .commit 必须等于
#    当前 HEAD 的 sha（见 §5.3）。

# ② 同批重建六个兄弟服务镜像 —— 不能只重建 core！
#    镜像 tag 必须与根 compose 里的一致，否则 compose 会静默沿用旧镜像。
( cd ../tellurion-data          && docker build -t tellurion/data:latest . )
( cd ../tellurion-broker        && docker build -t tellurion-broker:dev . )
( cd ../tellurion-agent         && docker build -t tellurion-ai-service:latest . )
( cd ../tellurion-risk          && docker build -t tellurion-risk:dev . )
( cd ../tellurion-strategy      && docker build -t tellurion-strategy:dev . )
( cd ../tellurion-analytics     && docker build -t tellurion-analytics:dev . )
( cd ../tellurion-orchestration && docker build -t tellurion-orchestration:dev . )

# ③ 让出端口（旧栈指向宿主部署库，必须先停；stop 不删容器，随时可恢复）
docker compose --profile full stop

# ④ 起隔离栈（9 个服务，--wait 等全部 healthy）
#    限流高额度只能从命令行给（override 里写死会被护栏拦下，见 §4.4）
RATE_LIMIT_PER_MINUTE=100000 docker compose -p tellurion-next -f docker-compose.yml \
    -f deploy/compose/isolated-test.override.yml --profile full up -d --wait

# ⑤ 冒烟
curl -s http://127.0.0.1:8085/readyz
```

- **陈旧镜像自检**（比时间，不比 tag）：每仓 `git log -1 --format='%h %cI'` 的提交时间必须早于对应镜像的 `docker images --format '{{.Repository}}:{{.Tag}} {{.CreatedAt}}'`。2026-11-12 实测过一次教训：只重建 core 时 ai-service 仍是 01:44 的旧镜像，而 agent 的 `787f9ff`（`GET /api/explore/review/pending`）是 16:25 提交——上游 404，core 的 `/api/review/pending` 就退化成 `ai_explore: unavailable`，看起来像"真缺实现"。
- 镜像 tag 变了（或 image ID 变了）compose 才会自动重建容器；拿不准就在 ④ 后加 `--force-recreate`。
- 覆盖层只做五件事：加独立 PG、把**八个**有库服务的 DSN 指过去（含 `orchestration-worker`）、把 core 与 worker 换成 HEAD 镜像并放大限流/打开 kill-switch、把 risk 快照与权威阶段钉成「能跑回测」（`RISK_SERVICE_RESOLVE_ENABLED=true` + `RISK_SERVICE_RESOLVE_TOKEN` 透传 + `ENGINE_AUTHORITY_PHASE=k3_after`）、把 analysis-service / worker 的 `STRATEGY_ASSET_RESOLVE_URL` 钉成 `http://strategy:8090`（原生 Linux Docker 宿主不解析根 compose 默认的 `host.docker.internal`；非 compose 的宿主机直跑仍用 yaml 的 `localhost:8090`）。**它必须叠加在根 `docker-compose.yml` 上**，不是第二份部署形态。
- **worker 是第 8 个 DB 消费者**：根 compose 默认 `DATABASE_HOST=host.docker.internal`（连宿主部署库）；覆盖层必须把它改到 `pg`。漏改的后果不是「跑不通」，而是**结果写进了另一个库**——完成态 run 在 core 读面全 500/404，同时污染宿主部署库。异步用例起 worker 用：
  ```bash
  docker compose -p tellurion-next -f docker-compose.yml \
      -f deploy/compose/isolated-test.override.yml \
      --profile full --profile orchestration-worker up -d --wait worker
  ```
- 删库重来：`docker compose -p tellurion-next -f docker-compose.yml -f deploy/compose/isolated-test.override.yml down -v`（`-v` 会删测试卷，不会碰部署库）。

## 3. 迁移账本验收（本栈实测）

| 项 | 结果 |
|---|---|
| 首启行数（2026-11-12 实测，历史读数） | `count=85`，`min(version)=1`，`max(version)=85`，`max(applied_at)=2026-11-12 16:02:05.260989+00` |
| **当前代码预期（2026-12-18 静态重算）** | `allMigrationStatements()` = **159** 条 ⇒ 空库首启账本应为 `count=159`、`max(version)=159` |
| 与迁移编号的关系 | 账本**按语句计数**，不是按迁移编号：编号已到 `Migration 091`，但一个编号常含多条 DDL（如 069–073 各为一条，`migrationStatements()` 的基础数组里还有多条无编号语句） |
| 二次/三次启动 | 行数不变、`max(applied_at)` 不变 ⇒ **零重放**（重启与重建容器各验一次） |

```bash
docker exec tellurion-next-pg-1 psql -U postgres -d tellurion -tAc \
  "select count(*),min(version),max(version),max(applied_at) from core_schema_migrations;"
```

- 迁移日志是 debug 级，`info` 下不输出「Applying migration」；**判定口径用账本时间戳**，不要用日志行数。
- 宿主部署库 `tellurion` **继续保持无账本 + 旧镜像**（本轮刻意不动）；下次用该 HEAD 镜像起正式栈即完成一次性接管。

## 4. 必需 env 与已知坑

### 4.1 数据库

- core / ai：「四键」`DATABASE_HOST` / `DATABASE_PORT` / `DATABASE_USER` / `DATABASE_PASSWORD` / `DATABASE_DATABASE`；覆盖层填 `pg:5432`。
- orchestration-worker：与 core 同「四键」——它写 core 的结果面与留痕面，**必须与 core 同库**。覆盖层填 `pg:5432`；漏改就会写进宿主部署库。worker 没有 HTTP 面，健康判据是「注册成功 + 能领到活」（`docker logs` 里有 claim 记录、编排 `GET /api/runs/jobs?status=running` 能看到它）。
- data：`DATABASE_URL`；risk / strategy / analytics / orchestration：各自的 `*_DATABASE_URL` / `*_DSN`。

### 4.2 装配期硬前置（缺一即拒起）

- `BROKER_URL` + `BROKER_CHANNEL=mock` + `BROKER_ALLOW_MOCK=true` + `BROKER_SERVICE_TOKEN`：启动时 GET `{BROKER_URL}/version` 对拍通道，对不上直接 fatal。broker 必须在栈里（默认 profile 已含）。
- **`RISK_SERVICE_RESOLVE_ENABLED=true`（覆盖层默认）**：`true` 是 fail-closed —— 装配期必须取到快照，取不到即拒起；`false` 虽能起服务，但走日频 go 引擎（写 `quant.run_provenance`）的 run 会以 `risk_rules_unavailable` 失败（`risk_rules_hash` 不再允许空串，E-V44-3）；`k3_after` 下日频引擎本就被 `validateRunAuthority` 拒绝，默认的 `event_kernel` 不写 `run_provenance`（见 §4.5 / §5.3）。地址必须用 compose 服务名 `RISK_SERVICE_RESOLVE_URL=http://risk:8089`（容器里的 localhost 是容器自己），覆盖层已写死。规则集由 `tellurion-risk` 启动时的 `SeedFactory` 自动灌入（四类 global 规则，`risk.rule_defs/revisions/snapshots` 属 risk 仓），空库无需额外夹具。
- **`RISK_SERVICE_RESOLVE_TOKEN`**：环境变量名以 `config/analysis-service.yaml` 的 `risk_service.resolve_token` 映射为准。仅当 risk 配了 `JWT_SECRET` 时必填（否则 401），签法见 §4.3；risk 无 secret 时本栈走 `AUTH_INSECURE_EXPOSURE=loopback-published` 开放态，空 token 不发 `Authorization` 头。
- **`ENGINE_AUTHORITY_PHASE=k3_after`**：事件内核是唯一权威引擎；未写 `kernel` 的回测请求经 `backtest.DefaultKernelForPhase` 进 `event_kernel`。写 `kernel:"go"`（日频）的 run 会在写 run 账本时被 `validateRunAuthority` 拒绝——这是 D6「不并行两套权威」的预期失败形态，不是故障。config 出厂值同样是 `k3_after`，覆盖层显式钉住防止换 config / 换镜像时静默回退。
- `AUTH_INSECURE=true`（或 `AUTH_INSECURE_EXPOSURE=loopback-published`）：容器绑 `0.0.0.0`，无 secret 时必须显式声明才放行。
- 容器内地址一律用 **compose 服务名**：`DATA_SERVICE_URL=http://data-service:8081`、`AI_SERVICE_URL=http://ai-service:8086`、`STRATEGY_ASSET_URL=http://strategy:8090`、`STRATEGY_ASSET_RESOLVE_URL=http://strategy:8090`；只有「访问宿主机上的东西」才用 `host.docker.internal`。覆盖层已为 analysis-service / worker 钉住 `STRATEGY_ASSET_RESOLVE_URL`，所以原生 Linux 宿主按 §2 ④ 原样起栈即可（2026-12-18 实测：不钉时 `host.docker.internal` 不可解析；显式 `http://strategy:8090` 后 10 容器全 healthy）。

### 4.3 认证三态取法（以 analysis-service 为准）

| 态 | 条件 | 结果 | 本栈 |
|---|---|---|---|
| 1 | 有 `JWT_SECRET` | 写面要 token + 角色（trader/admin） | — |
| 2 | 无 secret、无声明、回环绑定 | 进程起，写面 503 `auth_unavailable` | 容器形态不可得 |
| 3 | 无 secret + 显式声明（`AUTH_INSECURE=true` 或 `AUTH_INSECURE_EXPOSURE=loopback-published`） | 放开写面（WARN 披露） | **本栈默认**，UI 测试直接用 |
| 4 | 无 secret、无声明、非回环绑定 | 拒起 | — |

签 service token：`JWT_SECRET=... go run ./tools/issue_service_token.go -sub service:analysis -ttl 720h -capabilities run:execute,run:read`。
`-capabilities` 自 kit `v0.6.0` 起必填：不带声明的令牌在服务间校验侧 401、在 core 分析面能力闸上 403
（重签步骤见 `deploy/README.md` §服务令牌重签）。

### 4.4 测试专用开关（起栈命令行给）

- `RATE_LIMIT_PER_MINUTE=100000`：默认 600（ODR-079 F1；此前 100 会被正常 UI 导航耗尽）。UI/综合测试高频打面仍可能 429，**只能放在起栈命令行**（§2 ④）——写进 override 会被 `TestCompose_DefaultRateLimitIsOverridable` 判红：部署面写死高额度会让 env 覆盖变成安慰剂。重启用例若重新 `up`，记得带上这个前缀。
- `TRADING_EMERGENCY_TOKEN=dev-only-emergency-token`：不设时 `POST /api/execution/emergency-flatten` 恒 503（按设计）；该值仅限本机 mock 栈，由覆盖层给。

### 4.5 让 `risk_rules_hash` 有内容寻址的指纹（2026-12-18 起是默认路径）

口径前提（E-V44-3）：`RISK_SERVICE_RESOLVE_ENABLED=false` = **所有 run 失败**
（`risk_rules_unavailable`），不是"provenance 少一列"。覆盖层现在默认
`true` + `http://risk:8089` + 出厂规则集（risk 启动时 seed），**按 §2 起栈
即满足**，不需要再叠加临时 override。下面保留 2026-12-01 首次取证时的完整
路径（只重建 analysis-service、与 risk 侧 hash 对拍），用于排查「为什么这个
run 的身份是这一份规则」。

```powershell
# ① 干净 worktree 构建带 commit 身份的镜像（BUILD_COMMIT 让 /healthz.commit 与 engine_version 都不再是 devel/unknown）
git worktree add $env:TEMP\wt-ev443-risk <sha>
Push-Location $env:TEMP\wt-ev443-risk
docker build -f Dockerfile.service --build-arg BUILD_COMMIT=$env:BUILD_COMMIT -t tellurion-core:ev443-risk .
Pop-Location

# ② 本步在 2026-12-18 之后**可省略**：覆盖层已带
#      analysis-service.environment.RISK_SERVICE_RESOLVE_ENABLED: "true"
#      analysis-service.environment.RISK_SERVICE_RESOLVE_URL: http://risk:8089
#    只有排查「只重建 analysis-service」时才需要临时追加同名键（值与覆盖层一致）。

# ③ 只重建 analysis-service（沿用当前栈的既有覆盖层）
docker compose -p tellurion-next -f docker-compose.yml `
  -f deploy/compose/isolated-test.override.yml `
  up -d --no-deps --force-recreate --no-build analysis-service

# ④ 真跑一次（窗口与 §4.7 夹具一致；kernel 省略 ⇒ k3_after 下默认 event_kernel）
$body = @'
{"strategy":"momentum","initial_capital":1000000,
 "stock_pool":["000001.SZ","000002.SZ","600000.SH"],
 "strategy_params":{"lookback_days":10,"top_n":2},
 "start_date":"2026-10-01","end_date":"2026-12-17",
 "locked_params":{"fill_timing":"next_open","slippage_rate":0.001,"commission_rate":0.0003}}
'@
Invoke-WebRequest -Method Post -Uri http://127.0.0.1:8085/api/backtest `
  -ContentType application/json -Body $body -UseBasicParsing

# ⑤ 核对库里的原值，并与 risk 侧返回值逐字节对拍
docker exec tellurion-next-pg-1 psql -U postgres -d tellurion -t -A -F "|" -c `
  "select run_id, risk_rules_hash, version_hash, engine_version from quant.run_provenance where run_id='<上一步返回的 id>';"
Invoke-WebRequest -Method Post -Uri http://127.0.0.1:8089/api/risk/resolve `
  -Body '{"ruleset":"latest"}' -ContentType application/json -UseBasicParsing

# ⑥ 本步在 2026-12-18 之后**可省略**：覆盖层本身就带 resolve 开关，
#    没有临时 override 需要摘掉。只有临时追加过覆盖层时才需要 --force-recreate。
```

本次实测结果（2026-12-01，commit `9173d0c`，`status=completed`，34 笔成交；**当时是临时覆盖层，现在是默认**）：

```text
risk_rules_hash = 84a95d7db8e10e6cd4c4324325eed03940f648071e08e1fe0043cd66c6516b2d
version_hash    = f82f8a020c685a1eaff8a3d278cdaae8d7125374c4cf9313e182b27492132b06
engine_version  = 9173d0c
```

risk 侧 `POST /api/risk/resolve` 返回同一个 `risk_rules_hash`，证明该值来自本次
规则快照，不是拼接或默认值。**注意**：`engine_version` 的 commit 来自
`BUILD_COMMIT`；不传这个 build-arg 的镜像仍会显示 `devel`，那是
`CORE-V2-P1A-ENGINE-VERSION-STAMP` 的另一单，不要在本复现里绕过。同样的 build-arg
现在也注入 `/healthz.commit`（见 §2 ①），两处同源。

> **2026-12-18 起与 `k3_after` 的读面口径（`run_provenance` vs `reference_runs`）**：
> 覆盖层默认 `ENGINE_AUTHORITY_PHASE=k3_after`，未写 `kernel` 的请求走 `event_kernel`。
> 事件内核只写 `quant.reference_runs`（身份列：`engine` / `authority_phase` /
> `definition_hash` / `signals_hash` / `identity_json` / `metrics_json`），**不写**
> `quant.run_provenance` —— 后者只由日频 go 引擎在 `recordRunProvenance` 写入，而 go
> 引擎在 `k3_after` 下被 `validateRunAuthority` 拒绝。因此上面的 `select ... from
> quant.run_provenance` 在默认路径下**恒 0 行**，`GET /api/backtest/{id}/provenance`
> 也恒返回 **404 `job_not_found`**（该读面以 `quant.run_provenance` 为驱动表：无行 ⇒
> `job_not_found`，不是「回测不存在」，`GET /api/backtest/{id}` 与 `/report` 仍 200）。
> 事件内核 run 的身份证据改看 `quant.reference_runs`（§5.3）；本节 ⑤/⑥ 的
> `run_provenance` 对拍只在 `k3_before` + `kernel:"go"` 的历史形态成立。

### 4.6 data-service 在 `TUSHARE_TOKEN` 有值时拒起（2026-12-08 实测，**同日已修**）

`tellurion-data` `3f1c445` 启动即退出：

```text
data-service wiring failed: ingest: required numeric field has no declared unit:
tushare_macro.macro_series.value is required but declares no unit
(undetermined; refusing to default to share/yuan …)
```

根因：`DATA-SCHEMA-UNIT-GATE`（data `759b7b3`）要求必填数值列声明单位，而
`tushare_macro` 的 schema 里 `value` 是必填 float、没有单位——宏观序列的单位
本就随指标而变（`%` / 指数点 / 亿元 / 汇率），单值枚举表达不了。

**已修（data `185314d`，`DATA-MACRO-UNIT-ROW`）**：新增一等声明
`SchemaField.UnitFromRow`——数值列显式声明「单位随行」，同一 schema 必须有
一列必填 string 的 `unit` 承载每行单位，且与静态 `Unit` 互斥；macro adapter
按此声明。数据仓已补启用态回归（`TestRegisterConnectors_EnabledPathsPassUnitGate`），
所以「关闸态只记 warning、CI 全绿」这条缝也一并补上了。

因此下列临时规避**不再需要**，只在排查旧镜像时还有意义（$env 置空不生效，
compose 会回落 `.env`，必须走覆盖层）：

```yaml
# %TEMP%\v3-data-notoken.override.yml（历史规避，勿再用于新栈）
services:
  data-service:
    environment:
      TUSHARE_TOKEN: ""
```


### 4.7 冒烟夹具（行情 / 日历 / 标的；2026-12-18 新增）

`market.*` 的建表与写者都是 `tellurion-data`（本仓只读）。隔离栈里 data-service
与 core 共用同一个 PG，所以夹具只要在**同一个库的 `market` schema** 里 INSERT 行，
data-service 的 HTTP 读面就会把同一份数据交给 core。

```bash
# 栈 healthy 之后执行（可重放：日历/标的/板块 DO NOTHING；日线 DO UPDATE 刷新为当前夹具口径）
docker exec -i tellurion-next-pg-1 psql -U postgres -d tellurion \
  -v ON_ERROR_STOP=1 < deploy/seed/isolated-smoke.sql
```

夹具内容与口径（详见 SQL 文件头）：

| 表 | 内容 | 为什么这两条冒烟需要它 |
|---|---|---|
| `market.trading_calendar` | 2026-08-03 .. 2027-02-26 的工作日（SSE）；**无 `visible_at` 列**（非 A 集，schema 无该列，不经过 PIT 闸门） | 引擎的日历覆盖探测向 start/end 两侧各探 30 个自然日；窗口比回测区间窄会 409 |
| `market.ohlcv_daily_qfq` | 2026-09-01 .. 2026-12-17 工作日 × 3 票，确定性价格；`volume=65,743,697`、`turnover=close×65,743,697`；**`visible_at = trade_date 当日 15:00 Asia/Shanghai`（必填）** | 回测取数；手工单的参考价回看 30 天，末日必须在窗口内；ADT 量级支撑裁剪整手判据（见下）；data-service PIT 读面依赖 `visible_at` |
| `market.stocks` | 3 票（`000001.SZ` / `000002.SZ` / `600000.SH`）；**无 `visible_at` 列**（非 A 集，schema 无该列，不经过 PIT 闸门） | 票池与读面按 symbol 查 |
| `market.stock_sector_map` | 3 条板块映射；**`visible_at = anchor-150d 00:00 Asia/Shanghai`（A 集表必填）** | 表达式层 `sector` 字段可用性探测；不参与本次两条链的裁决 |

**PIT 列（`visible_at`，必需，不是可选）**：data-service 的行情读面按
`visible_at <= as_of` 过滤，缺该值（NULL）的行会被直接丢弃；区间内可用行为 0 时
`GET /datasets/resolve` 返回 500，core 的回测随即失败（错误样例见 §5.3）。
夹具已为 `market.ohlcv_daily_qfq` 全部行写入 `visible_at`（`trade_date` 当日
15:00 `Asia/Shanghai`，与 `market.DailyVisibleAt` 同口径），并让
`ON CONFLICT DO UPDATE` 同步刷新；`market.stock_sector_map` 同属 data 的 A 集 12 表，
也写入 `visible_at`（`anchor-150d 00:00 Asia/Shanghai`，回测窗口起点前可见）。
`market.trading_calendar` / `market.stocks` 不在 A 集 12 表内，data 侧 schema 没有
`visible_at` 列，也不经过该 PIT 闸门，**不补也不该补**（加列会直接报列不存在）。
已灌过旧夹具的库重跑本夹具即可补齐（日线 / 板块映射走 `DO UPDATE`）。

**ADT 与裁剪期望值（从夹具可推）**：三票日线 `volume` 恒为 65,743,697 ⇒ 流动性门取
20 日中位 ADT = 65,743,697。`risk.liquidity.participation_cap=0.005` 时裁剪上限
`floor(65,743,697 × 0.005) = floor(328,718.485) = 328,718` 股；`600000.SH` 主板整手
（100 股）向下归一 ⇒ `328,700` 股。旧夹具 `volume=1,000,000` 会裁出 5,000（已是整百），
触发不了 `328,718→328,700`，所以 2026-12-18 起改为当前量级。

**黑名单**：本夹具**不灌**。risk 的出厂规则集（`SeedFactory`：position_sizing /
regime / stop_loss / take_profit）不含 `governance_blacklist` 族，快照不下发该族，
黑名单门启动日志如实记 **`not_enabled`**（另有 `tradability_check: not_configured`；
两者都不会被读成「没有名单而放行」）。要演练名单门需在 tellurion-risk 侧登记条目并
下发该族（名单真相与审批面归 risk 仓），不属于本轮两条冒烟的前置。

**风险规则**：同样不需要 SQL 夹具 —— risk 启动即 seed 四类 global 规则（幂等、
不覆盖人工改动），且 seed 完成后才 Listen，`wait-for-deps.sh` 等端口就绪时规则
已 active。自证：

```bash
curl -s -X POST http://127.0.0.1:8089/api/risk/resolve \
  -H 'Content-Type: application/json' -d '{"ruleset":"latest"}' | jq -r .risk_rules_hash
```

返回 64 位小写 hex 即算通过。`k3_after` 默认 `event_kernel` 下 `quant.run_provenance`
恒 0 行（见 §4.5 / §5.3），不要拿它做对拍；`risk_rules_hash` 是 risk 快照自身的身份。

### 4.8 第二态回环真栈（TE-X1-02：宿主机二进制，非容器）

**为什么只能宿主机直跑**：容器形态必须绑 `0.0.0.0`；无 `JWT_SECRET` 且未声明
`AUTH_INSECURE` / `AUTH_INSECURE_EXPOSURE` 时按第 4 态直接拒起（`pkg/bootstrap.DecideAuthStartup`）。
第二态（无 secret + 无声明 + **回环绑定**）只有宿主机二进制能跑：进程正常起，读面公开，
写面 / 受保护端点一律 `503 auth_unavailable`。本配方对应
[`docs/test-plans/v3-e2e.yaml`](test-plans/v3-e2e.yaml) 的 `TE-X1-02` 重开条件；
可执行矩阵封装在 [`deploy/scripts/second-state-smoke.sh`](../deploy/scripts/second-state-smoke.sh)。

**前置（隔离栈）**：按 §2 起好隔离栈，至少保留 `pg`（宿主 `127.0.0.1:15432`）、
`data-service`（`8081`）、`broker`（`8091`）、`risk`（`8089`，若
`RISK_SERVICE_RESOLVE_ENABLED=true`）。`/api/stocks/count` 会反代 data-service，
所以 data-service 必须是**开放态**（隔离栈默认）；若它配了 `JWT_SECRET`，第二态无 token
转发会得到上游 401 → core 502，这不是本矩阵的通过条件。`second-state-smoke.sh` 除
`/healthz` 外会额外探测无 token `GET ${DATA_SERVICE_URL%/}/stocks`（core 由该端点派生
`/api/stocks/count`）：非 `200`（或 curl 非零）时**仅** `second_state_read_stocks_count`
记 `BLOCKED`（不冒充 FAIL 也不计 PASS，无 FAIL 时脚本 `overall_exit=2`），矩阵 1/2/3 与
全闸对照照常实测。注意根 `docker-compose.yml` 的 `data-service` 有
`JWT_SECRET: ${JWT_SECRET:-}`——若 shell 全局导出了 `JWT_SECRET`，`docker compose up`
会把它一并传给 `data-service` 使其落入第 1 态；要保持本节默认开放态，可在仓外 override
给 `data-service.environment` 单独设 `JWT_SECRET: ""`（不改动仓内 compose 文件）。
夹具（§4.7）不是第二态矩阵的必需项，空库 `count=0` 仍返回 200。

**端口 / 容器冲突处理**：

- 第二态进程默认监听 `127.0.0.1:18085`，与容器内 `analysis-service` 的 `:8085` 不冲突；
  若 `18085` 被占用，换 `SERVER_PORT`（如 `18086`），并同步改下面的 URL / 脚本 `SECOND_STATE_PORT`。
- 全闸栈（第 1 态）若也占着 `8081/8089/8091/15432`，第二态二进制需要这些依赖仍在跑：
  **先停全闸 core 容器**（`docker compose -p tellurion-next -f docker-compose.yml \
  -f deploy/compose/isolated-test.override.yml stop analysis-service`），保留 pg / data / risk /
  broker / strategy；不要为了腾端口把依赖一起停掉。
- 若要两个 core 同时跑：全闸栈换端口（如 real-auth 覆盖层的 `9085`，见
  [`docs/runbook.md`](runbook.md) §5.1），第二态用 `18085`；**不要**让第二态绑非回环地址
  （会落到第 4 态拒起）。
- 宿主机二进制启动前，shell 里必须没有 `JWT_SECRET` / `AUTH_JWT_SECRET` /
  `AUTH_INSECURE` / `AUTH_INSECURE_EXPOSURE`（配置里 `auth.*` 出厂值均为关；
  残留环境变量会把它推去第 1 / 3 态）。

#### 4.8.1 构建与启动（Linux / macOS）

```bash
cd <core 仓根>
go build -o /tmp/tellurion-analysis ./cmd/analysis

unset JWT_SECRET AUTH_JWT_SECRET AUTH_INSECURE AUTH_INSECURE_EXPOSURE
unset DATABASE_URL

export CONFIG_PATH="$PWD/config/analysis-service.yaml"
export DATABASE_HOST=127.0.0.1 DATABASE_PORT=15432
export DATABASE_USER=postgres DATABASE_PASSWORD=postgres DATABASE_DATABASE=tellurion
export DATA_SERVICE_URL=http://127.0.0.1:8081
export RISK_SERVICE_RESOLVE_ENABLED=true
export RISK_SERVICE_RESOLVE_URL=http://127.0.0.1:8089
export RISK_SERVICE_RESOLVE_TOKEN=
export STRATEGY_ASSET_RESOLVE_URL=http://127.0.0.1:8090
export BROKER_URL=http://127.0.0.1:8091
export BROKER_CHANNEL=mock BROKER_ALLOW_MOCK=true
export BROKER_SERVICE_TOKEN=dev-only-mock-token BROKER_ACCOUNT_ID=mock
export SERVER_HOST=127.0.0.1 SERVER_PORT=18085
export RATE_LIMIT_PER_MINUTE=100000

/tmp/tellurion-analysis
```

> 若隔离栈 risk 配了 `JWT_SECRET`，把 `RISK_SERVICE_RESOLVE_TOKEN` 填成 service token
> （签法见 §4.3）；隔离栈默认 risk 无 secret，留空即可。若不想依赖 risk，可把
> `RISK_SERVICE_RESOLVE_ENABLED=false`（仅让服务起，回测会因规则身份缺失失败；第二态矩阵不跑回测）。

启动日志必须出现第二态标记（不是 `JWT enabled`，也不是 `INSECURE open-access`）：

```json
{"level":"warn","state":"unavailable","bind":"127.0.0.1","message":"auth: no JWT secret and no explicit declaration — starting DEGRADED: write and protected endpoints return 503 auth_unavailable, reads stay public. ..."}
```

#### 4.8.2 构建与启动（Windows PowerShell）

```powershell
Set-Location <core 仓根>
go build -o "$env:TEMP\tellurion-analysis.exe" ./cmd/analysis

Remove-Item Env:JWT_SECRET, Env:AUTH_JWT_SECRET, Env:AUTH_INSECURE, Env:AUTH_INSECURE_EXPOSURE -ErrorAction SilentlyContinue
Remove-Item Env:DATABASE_URL -ErrorAction SilentlyContinue

$env:CONFIG_PATH = "$PWD\config\analysis-service.yaml"
$env:DATABASE_HOST='127.0.0.1'; $env:DATABASE_PORT='15432'
$env:DATABASE_USER='postgres'; $env:DATABASE_PASSWORD='postgres'; $env:DATABASE_DATABASE='tellurion'
$env:DATA_SERVICE_URL='http://127.0.0.1:8081'
$env:RISK_SERVICE_RESOLVE_ENABLED='true'
$env:RISK_SERVICE_RESOLVE_URL='http://127.0.0.1:8089'
$env:RISK_SERVICE_RESOLVE_TOKEN=''
$env:STRATEGY_ASSET_RESOLVE_URL='http://127.0.0.1:8090'
$env:BROKER_URL='http://127.0.0.1:8091'
$env:BROKER_CHANNEL='mock'; $env:BROKER_ALLOW_MOCK='true'
$env:BROKER_SERVICE_TOKEN='dev-only-mock-token'; $env:BROKER_ACCOUNT_ID='mock'
$env:SERVER_HOST='127.0.0.1'; $env:SERVER_PORT='18085'
$env:RATE_LIMIT_PER_MINUTE='100000'

& "$env:TEMP\tellurion-analysis.exe"
```

#### 4.8.3 期望矩阵与 curl 命令

| # | 栈 / 态 | 请求 | 期望 HTTP | 响应体关键字段 |
|---|---|---|---|---|
| 1 | 第二态（`127.0.0.1:18085`） | `POST /api/backtest`（body `{}`，无 Authorization） | **503** | `code == "auth_unavailable"`；`error` 非空（以 `authentication is not configured` 开头） |
| 1b | 第二态 | `POST /api/execution/orders`（body `{}`，无 Authorization） | **503** | 同上（不得 200 / 400 冒充 503） |
| 2 | 第二态 | `GET /healthz`（无 Authorization） | **200** | `status == "healthy"`、`service == "analysis-service"`、`commit`、`timestamp` |
| 3 | 第二态 | `GET /api/stocks/count`（无 Authorization） | **200** | `count`（整数）、`by_status`（对象）、`latest_date`（字符串或 null） |
| 4 | 全闸栈（第 1 态，`E2E_FULL_AUTH_URL`） | `POST /api/backtest`（body `{}`，无 Authorization） | **401** | `error == "missing Authorization header"` |
| 5 | 全闸栈 | `GET /api/auth/admin/users`（`Authorization: Bearer <viewer token>`） | **403** | `error == "insufficient role"`、`have == "viewer"`、`need == ["admin"]` |

```bash
# 第二态写面：两条都必须 503 + code=auth_unavailable（空 body 会在鉴权后 400，503 证明鉴权先拦）
curl -sS -i -X POST http://127.0.0.1:18085/api/backtest \
  -H 'Content-Type: application/json' -d '{}'
curl -sS -i -X POST http://127.0.0.1:18085/api/execution/orders \
  -H 'Content-Type: application/json' -d '{}'

# 第二态公开读面：200（/healthz 不碰库；/api/stocks/count 依赖开放态 data-service 200）
curl -sS -i http://127.0.0.1:18085/healthz
curl -sS -i http://127.0.0.1:18085/api/stocks/count

# 全闸栈对照：无 token 写面 401；viewer 调 admin 面 403（E2E_VIEWER_TOKEN 来自同一 JWT_SECRET）
export E2E_FULL_AUTH_URL=http://127.0.0.1:8085
export E2E_VIEWER_TOKEN=<viewer access token>
curl -sS -i -X POST "$E2E_FULL_AUTH_URL/api/backtest" \
  -H 'Content-Type: application/json' -d '{}'
curl -sS -i "$E2E_FULL_AUTH_URL/api/auth/admin/users" \
  -H "Authorization: Bearer $E2E_VIEWER_TOKEN"
```

> Windows PowerShell 用 `curl.exe` 执行同样参数（单引号 JSON 可直接保留）；
> 环境变量按 §4.8.2 设置。**不要**在 Windows 上另找 PowerShell 版脚本——没有，
> 按本节命令手工跑即可。

**全闸栈（第 1 态）与 viewer token 取法**：复用隔离栈，只需带 `JWT_SECRET` 重建
`analysis-service`（`JWT_SECRET` 优先于 compose 里的 `AUTH_INSECURE=true`）。
**只重建 `analysis-service`**，让 `data-service` 保持开放态——这样第二态宿主进程的
`/api/stocks/count` 才能拿到上游 200；若把 data-service 也重建为全闸，第二态无 token
转发会变成 502。

```bash
export JWT_SECRET=$(openssl rand -hex 32)
docker compose -p tellurion-next -f docker-compose.yml \
  -f deploy/compose/isolated-test.override.yml \
  up -d --no-deps --force-recreate --no-build analysis-service
# 等 /healthz 200；库为空时先引导首个管理员，再建 viewer 并登录取 token：
curl -sS -X POST http://127.0.0.1:8085/api/auth/bootstrap \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin-pass-123"}'
ADMIN_TOKEN=$(curl -sS -X POST http://127.0.0.1:8085/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"admin","password":"admin-pass-123"}' | jq -r .access_token)
curl -sS -X POST http://127.0.0.1:8085/api/auth/admin/users \
  -H "Authorization: Bearer $ADMIN_TOKEN" -H 'Content-Type: application/json' \
  -d '{"username":"viewer","password":"viewer-pass-123","role":"viewer"}'
E2E_VIEWER_TOKEN=$(curl -sS -X POST http://127.0.0.1:8085/api/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"username":"viewer","password":"viewer-pass-123"}' | jq -r .access_token)
export E2E_FULL_AUTH_URL=http://127.0.0.1:8085 E2E_VIEWER_TOKEN
```

- 库已有用户时 `bootstrap` 会 403 `bootstrap window is closed`：改用已有管理员登录，
  或由管理员签发 viewer，再登录取 token（口令 ≥8 位；token 不落盘、不进证据）。
  PowerShell 里取 token 用 `(curl.exe ... | ConvertFrom-Json).access_token` 代替 `jq -r`。
- 测完恢复隔离栈默认开放态：`unset JWT_SECRET` 后再执行一次同一条
  `up -d --no-deps --force-recreate --no-build analysis-service`。
- 若使用独立的 real-auth 覆盖层（`9085` 等端口），按 [`docs/runbook.md`](runbook.md) §5.1
  起栈并设置 `E2E_FULL_AUTH_URL=http://127.0.0.1:9085`；注意其镜像 tag 是
  `tellurion-core:realauth`（按需先 `docker build -f Dockerfile.service -t tellurion-core:realauth .`）。

#### 4.8.4 一键脚本

```bash
export E2E_FULL_AUTH_URL=http://127.0.0.1:8085
export E2E_VIEWER_TOKEN=<viewer access token>
bash deploy/scripts/second-state-smoke.sh
```

脚本行为：从本仓构建 `./cmd/analysis`；以**显式剔除** `JWT_SECRET` / `AUTH_JWT_SECRET` /
`AUTH_INSECURE` / `AUTH_INSECURE_EXPOSURE` 的环境在 `127.0.0.1:18085` 起第二态进程；
校验启动日志为降级态；逐条执行上面的 503 / 200 / 401 / 403 矩阵并输出
`PASS` / `FAIL` / `BLOCKED` 与真实 `curl_exit`；最后打印 `overall_exit`。
缺 `E2E_FULL_AUTH_URL`、缺 `E2E_VIEWER_TOKEN`、缺 data / risk / broker / PG 或端口被占，
一律输出 `BLOCKED` 并非零退出——**不得把 BLOCKED 记成 pass**。上游 data-service 可达
但无 token `GET /stocks` 非 200（非开放态）时，仅 `second_state_read_stocks_count` 记
`BLOCKED`（无 FAIL 时 `overall_exit=2`），其余格照常实测。可覆盖的 env 与
§4.8.1 同名（如 `SECOND_STATE_PORT`、`DATABASE_PORT`、`DATA_SERVICE_URL` 等）。
若实测状态码 / 响应体与上表不符，脚本按实际输出记 `FAIL`（非零）；这是缺陷，**不要**
改文档或 auth 实现去迁就结果，按缺陷登记。

## 5. 综合测试端点矩阵（2026-11-12 实测，空库 + mock 通道）

| 方法 | 路径 | 实测 | 说明 |
|---|---|---|---|
| GET | `/api/execution/orders` | 200 | `{"count":N,"orders":[...]}` |
| GET | `/api/execution/orders/:id` | 200 | 未命中回落 trader 查询 |
| GET | `/api/execution/positions` | 200 | `{"count":0,"positions":[]}` |
| GET | `/api/execution/account` | 200 | `total_assets=100000000 cash=100000000` |
| POST | `/api/execution/orders` | **201** | body `{"symbol":"600000","side":"long","type":"market","quantity":100}` → `order_id=core-...` |
| POST | `/api/execution/orders/:id/cancel` | 200 | `{"status":"cancelled"}`（mock 通道 pending 单可撤） |
| POST | `/api/execution/emergency-flatten` | 200 | 需 `Authorization: Bearer dev-only-emergency-token` + body `{"reason":...,"confirmation_token":...}`；无 token = 401，token 不符 = 403 |
| GET | `/api/signals` | 200 | `{"signals":[],"count":0,"limit":100}` |
| GET | `/api/review/pending` | 200 | `{"pending":0,"as_of":"...","sources":[{"name":"ai_explore","status":"available","pending":0}]}` —— 前提是 ai-service 用 agent HEAD 重建（上游 `GET /api/explore/review/pending`）；旧镜像会 404 并让该源退化为 `unavailable` |
| GET | `/api/factor-analytics/factors` | 200 | `{"factors":[],"supported":["momentum","value","quality"]}` |
| GET | `/api/factor-analytics/factors/{factor}/returns` | 200 | 空库返回 `points:[]` + `start_date/end_date`（默认 90 天窗口） |
| GET | `/api/factor-analytics/factors/{factor}/ic` | 200 | 同上 |

- 空心数据（`[]`）是**空库的正常结果**，不是接口不可用；判可用看状态码与响应形状。
- 限流放大后仍建议 UI 测试用例之间复用连接，避免瞬时打爆。

### 5.3 冒烟 A：从零起栈 → 一笔 event_kernel 回测（Round A 关键路径）

**判据链**：`/readyz` 全 ok → 回测返回非空结果 → 响应 metrics 与 DB 逐值一致。
以下命令按「宿主侧 curl + 容器内 psql」写；`jq` 不在机上时用 python -m json.tool 代替。

```bash
# 0) 版本自证：commit 必须等于构建镜像时传入的 BUILD_COMMIT
curl -s http://127.0.0.1:8085/healthz | jq -r .commit

# 1) 就绪：analysis 的 readyz checks 共四项 —— database / schema / sandbox_pit_audit /
#    universe_listing；判据是 status=ready 且 database/schema 双 ok。其余服务各自 readyz 200
#    （broker 无 /readyz 是设计，用 /healthz 判）。
#    后两项是**降级可观测**：显式 stock_pool 的冒烟不依赖它们；若为 unavailable（形如
#    "unavailable: <原因>"），不判失败，但必须在报告里原样写明（尤其
#    universe_listing=unavailable：票池不做按日在市过滤，退化为请求票池）。
curl -s http://127.0.0.1:8085/readyz | tee /tmp/readyz.json | jq .
jq -e '.status=="ready" and .checks.database=="ok" and .checks.schema=="ok"' /tmp/readyz.json
jq '{sandbox_pit_audit:.checks.sandbox_pit_audit, universe_listing:.checks.universe_listing}' /tmp/readyz.json
for p in 8081 8085 8086 8087 8088 8089 8090; do
  printf '%s -> %s\n' "$p" "$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:$p/readyz)"
done
curl -s -o /dev/null -w 'broker healthz -> %{http_code}\n' http://127.0.0.1:8091/healthz

# 2) 装夹具（§4.7；窗口与夹具锚点 2026-12-17 对齐；夹具已含 PIT 列 visible_at，
#    自检输出 ohlcv_daily_qfq_visible_at_null / stock_sector_map_visible_at_null 必须为 0）
docker exec -i tellurion-next-pg-1 psql -U postgres -d tellurion \
  -v ON_ERROR_STOP=1 -v anchor=2026-12-17 < deploy/seed/isolated-smoke.sql

# 3) 起一笔回测：**不写 kernel** ⇒ k3_after 下默认 event_kernel
cat > /tmp/bt.json <<'JSON'
{"strategy":"momentum","initial_capital":1000000,
 "stock_pool":["000001.SZ","000002.SZ","600000.SH"],
 "strategy_params":{"lookback_days":10,"top_n":2},
 "start_date":"2026-10-01","end_date":"2026-12-17",
 "locked_params":{"fill_timing":"next_open","slippage_rate":0.001,"commission_rate":0.0003}}
JSON
curl -s -X POST http://127.0.0.1:8085/api/backtest \
  -H 'Content-Type: application/json' -d @/tmp/bt.json | tee /tmp/bt-resp.json | jq .

# 判据：
#   - status == "completed"；
#   - metrics 非空（至少 total_return / annual_return / sharpe_ratio / max_drawdown 四项）；
#   - total_trades > 0（夹具给了约 79 个交易日 × 3 票的确定性行情，空结果就是取数链断了）。
```

**夹具 PIT 列（`visible_at`）是步骤 3 的硬前置，不是可选**：

- `market.ohlcv_daily_qfq.visible_at` 必须非空，口径 = `trade_date` 当日 15:00
  `Asia/Shanghai`（日线收盘可见）。夹具（§4.7）已写入全部行，且
  `ON CONFLICT DO UPDATE` 会刷新 `visible_at`，可重放。
- data-service 的行情读面依赖该列做 `visible_at <= as_of` 过滤。若夹具漏写或旧库
  未重灌（`visible_at IS NULL`），读面会把行整批丢弃并返回：

  ```json
  {"error":{"code":"internal","message":"serving: bar source returned rows without knowledge_time: 168 row(s) dropped in 2026-10-01T00:00:00Z..2026-12-17T00:00:00Z"}}
  ```

  区间内没有可用 bar 时 `GET /datasets/resolve` 返回 500，`POST /api/backtest` 随之为
  500，日志形如：

  ```text
  计算身份视图失败: 数据版本解析失败: dataset_version_unavailable: GET /datasets/resolve ... 500
  ```

  遇到上述报错先重跑步骤 2（夹具会补齐日线 / 板块映射的 `visible_at`），不要去改
  身份实现或放宽 PIT 判据。
- `market.stock_sector_map` 同属 data 的 A 集 12 表，夹具同样写入 `visible_at`
  （`anchor-150d 00:00 Asia/Shanghai`）；`market.trading_calendar` 与 `market.stocks`
  不在 A 集 12 表内，data 侧 schema 无 `visible_at` 列，不参与该 PIT 闸门，夹具不写
  该列（也不能写，列不存在）。

**响应 metrics 与 DB 同源核对**（同一 `run_id`，两边必须逐值相等）：

```bash
RUN_ID=$(jq -r .id /tmp/bt-resp.json)

# 结果面：落盘状态必须是 completed（core 是 run.backtest_results 的唯一写者）
docker exec tellurion-next-pg-1 psql -U postgres -d tellurion -tAc \
  "select result_status from run.backtest_results where run_id='$RUN_ID';"

# 读面：GET /:id 是 job envelope，指标在 .result 内（POST 响应本身是平铺的 BacktestResponse）；
# /report 是平铺的结果体。逐键与 POST 响应比对（任选其一，这里两条都列出）：
curl -s http://127.0.0.1:8085/api/backtest/$RUN_ID | \
  jq -S '.result | {total_return,annual_return,sharpe_ratio,max_drawdown,total_trades}' > /tmp/bt-db.json
curl -s http://127.0.0.1:8085/api/backtest/$RUN_ID/report > /tmp/bt-report-full.json
jq -S '{total_return,annual_return,sharpe_ratio,max_drawdown,total_trades}' /tmp/bt-report-full.json > /tmp/bt-report.json
jq -S '{total_return,annual_return,sharpe_ratio,max_drawdown,total_trades}' /tmp/bt-resp.json > /tmp/bt-post.json
diff -u /tmp/bt-post.json /tmp/bt-db.json
diff -u /tmp/bt-post.json /tmp/bt-report.json

# 权威归属与身份来源：k3_after 默认 event_kernel 只写 quant.reference_runs（不写 run_provenance）
docker exec tellurion-next-pg-1 psql -U postgres -d tellurion -tAc \
  "select engine, authority_phase, definition_hash, signals_hash, identity_json from quant.reference_runs where run_id='$RUN_ID';"

# 14 个指标逐值对拍：reference_runs.metrics_json ↔ /report（平铺）
docker exec tellurion-next-pg-1 psql -U postgres -d tellurion -tAc \
  "select metrics_json from quant.reference_runs where run_id='$RUN_ID';" > /tmp/ref-metrics.json
METRICS_JQ='{status,total_return,annual_return,sharpe_ratio,sortino_ratio,max_drawdown,max_drawdown_date,win_rate,total_trades,win_trades,lose_trades,avg_holding_days,calmar_ratio,fill_timing}'
jq -S "$METRICS_JQ" /tmp/ref-metrics.json > /tmp/ref-metrics-norm.json
jq -S "$METRICS_JQ" /tmp/bt-report-full.json > /tmp/bt-report-norm.json
diff -u /tmp/ref-metrics-norm.json /tmp/bt-report-norm.json

# /provenance 语义（按设计）：该读面以 quant.run_provenance 为驱动表，事件内核不写该表 ⇒
# 404 job_not_found。它表示「没有 run_provenance 行」，不是「回测不存在」（/:id 与 /report 仍 200）。
code=$(curl -s -o /tmp/prov.json -w '%{http_code}' http://127.0.0.1:8085/api/backtest/$RUN_ID/provenance)
test "$code" = "404"
jq -e '.code=="job_not_found"' /tmp/prov.json
docker exec tellurion-next-pg-1 psql -U postgres -d tellurion -tAc \
  "select (select count(*) from quant.run_provenance where run_id='$RUN_ID'), (select result_status from run.backtest_results where run_id='$RUN_ID');"
```

判据：`result_status='completed'`；两次 `diff` 均无输出（五键 / 14 指标逐值相等）；
`reference_runs` 恰 1 行且 `engine='event_kernel'`、`authority_phase='k3_after'`、
`definition_hash` 为 64 位小写 hex 非空、`signals_hash` 为空串（策略路径）或 64 位 hex、
`identity_json` 为**显式身份视图**（非 `{}`）：`identities` 必须同时含五身份
`dataset_snapshot_hash` / `params_hash` / `version_hash` / `risk_rules_hash` / `fill_timing`，
每项为 `{key,status:bound|unbound,value?,reason?}`，`key` 与键名一致、`status` 只能
`bound|unbound`；`bound` 时 `value` 非空（hash 项为 64 位小写 hex），`unbound` 时
`value` 为空且 `reason` 非空；`binding.status` 必须显式 `bound|unbound`（`unbound` 时带
`reason`，`bound` 时四个 binding 字段至少一项 `bound`），四字段同样逐项显式；
本路径 `risk_rules_hash` 必须 `unbound` + `reason=not_consumed_by_engine`，
未带策略资产引用时 `version_hash` 必须 `unbound` + `reason=strategy_ref_not_provided`，
`fill_timing` 为 `bound` + `value=same_close`；
`/provenance` 为 404 `job_not_found` 且 `run_provenance` 计数为 0、结果面为 `completed`。
任一不成立即算冒烟失败——**不许**把「响应有数、库里空」记成通过。

> **为什么 `/provenance` 是 404 而不是 500 `provenance_missing`**：读面 SQL 以
> `quant.run_provenance` 为驱动表（`FROM quant.run_provenance r LEFT JOIN run.backtest_results`），
> 无留痕行时查询直接 `ErrNoRows` → handler 的 `job_not_found`；只有「留痕有行、结果缺失/失败」
> 才进入 `provenance_not_ready` / `provenance_missing` 分支。事件内核 run 的身份在
> `quant.reference_runs`；**404 是驱动表无留痕，不等于身份缺失，也不等于身份齐备**——
> 两者要分别断言（404 一条、`identity_json` 五身份一条），不能混为一谈。

### 5.4 冒烟 B：一笔手工单走完整风控链（流动性裁剪 + 整手）

**前置与期望值推导（全部可从夹具与配置推出）**：

- 出厂规则集 `max_position_weight = 0.12`（risk `SeedFactory` 的 `global-position-sizing-v1`），
  mock 账户权益 100,000,000。
- 流动性参与率上限 `risk.liquidity.participation_cap` 生效值必须为 **0.005**
  （QA B-2 通过 runtime_override 设置；yaml 种子默认 0.1，新栈需先设，见下）。
- 夹具（§4.7）`market.ohlcv_daily_qfq.volume = 65,743,697`（三票恒定）⇒ 20 日中位
  ADT = 65,743,697 ⇒ 裁剪上限 `floor(65,743,697 × 0.005) = floor(328,718.485) = 328,718` 股；
  `600000.SH` 主板整手（100 股）向下归一 ⇒ **328,700** 股。
- 请求 `600000.SH` long limit **350,000 股 @ 10.00** + 必填 `decision_id`（32 位小写 hex）：
  目标权重 = 350,000 × 10 / 100,000,000 = **3.5% ≤ 12%** ⇒ 过 `CheckOrder` 权重前置门
  （不会 422 `position_weight`）与 `bounds` 门；350,000 > 328,718 ⇒ 触发 `liquidity` 裁剪
  并落到整手（2026-12-18 旧示例 2,000,000 股权重 18.45% 被前置 422 拒，进不了裁剪）。

```bash
# ① 确认生效参与率 = 0.005。若 effective_value != 0.005：
#    governance_value 非空 ⇒ 由 risk 治理快照决定，PUT 覆盖不了（需改治理面）；
#    governance_value 为空 ⇒ 用 runtime_override 写入（本栈 open-access 可直接 PUT；有鉴权需 admin token）
curl -s http://127.0.0.1:8085/api/risk/manual-order-params | \
  jq '.params[] | select(.key=="risk.liquidity.participation_cap") |
      {effective_value,effective_source,stored_value,governance_value,seed_value}'
curl -s -X PUT http://127.0.0.1:8085/api/risk/manual-order-params \
  -H 'Content-Type: application/json' \
  -d '{"changes":[{"key":"risk.liquidity.participation_cap","value":0.005}],"reason":"B-2 裁剪整手冒烟"}' | jq .

# ② 下单：decision_id 必填（缺它 400 decision_id_required）；显式 price=10 让权重与
#    裁剪量只依赖夹具 ADT，不随参考价口径漂移
curl -s -X POST http://127.0.0.1:8085/api/execution/orders \
  -H 'Content-Type: application/json' \
  -d '{"symbol":"600000.SH","side":"long","type":"limit","quantity":350000,"price":10,
       "decision_id":"0a1b2c3d4e5f60718293a4b5c6d7e8f9"}' \
  | tee /tmp/order-resp.json | jq .
```

判据（全部成立才算通过）：

| 断言 | 期望 | 来源 |
|---|---|---|
| HTTP | **201**（拒绝会是非 2xx + `code`；503 是装配错误，不是风控拒绝） | 执行入口 |
| `risk_chain.preset` | `"manual_order"` | 预设 |
| `risk_chain.verdict` | `"adjudicated"`（至少一道门真的判过且放行）。若 `"rejected"` 看 `risk_chain.gates` 里 reject 的门；`"not_adjudicated"` 属装配错误 | 链裁决 |
| `risk_chain.gates` | `bounds` 与 `liquidity` 均 `status="pass"`；其余门按实际（`not_evaluated` 或已接线时 `pass`） | 链裁决 |
| `risk_chain.clip.clipped` | `true`，`reasons` 含 `participation→0.005` 与 `board_lot_rounding→328700（原始裁剪量 328718）` | `floor(65,743,697×0.005)` + 主板整手 |
| `requested_quantity` | `350000` | 请求量 |
| `clipped_quantity` | `328718`（原始裁剪上限，风控口径不做整手取整） | `floor(ADT×0.005)` |
| `risk_chain.clip.quantity` | `328700`（整手归一后的可申报量） | `floor(328718/100)×100` |
| `submitted_quantity` | `328700`（broker 实际收到量，`% 100 == 0`） | 链归一后报送 |
| `quantity` | `328700`（回执订单数量与报送量一致） | broker 回执 |
| `order_id` | 非空（mock 通道已受理） | broker 回执 |

```bash
jq -e '
  (.risk_chain.preset == "manual_order")
  and (.risk_chain.verdict == "adjudicated")
  and (.risk_chain.clip.clipped == true)
  and (.risk_chain.clip.quantity == 328700)
  and (.risk_chain.clip.reasons | any(. == "participation→0.005"))
  and (.risk_chain.clip.reasons | any(contains("328718")))
  and (.requested_quantity == 350000)
  and (.clipped_quantity == 328718)
  and (.submitted_quantity == 328700)
  and (.quantity == 328700)
  and (.order_id != null and .order_id != "")
  and ([.risk_chain.gates[] | select(.gate == "bounds")][0].status == "pass")
  and ([.risk_chain.gates[] | select(.gate == "liquidity")][0].status == "pass")
' /tmp/order-resp.json
```

反证腿（同一栈、不必重起）：把 `quantity` 改成 `100`（同样带 `decision_id`），
必须 201 且 `risk_chain.clip` **缺省**（`clipped=false`）、`submitted_quantity`
与请求量一致——证明裁剪不是恒真分支。


## 6. 已知限制

- `broker` 无 `/readyz`（G4 已裁不补）；就绪判据用 `/healthz` + core 的 `readyz`。
- `GET /api/review/pending` 的 `ai_explore` 源依赖 ai-service 镜像与 agent HEAD 一致：旧镜像（早于 agent `787f9ff`）没有 `/api/explore/review/pending`，该源退化 `unavailable`。2026-11-12 实测踩过这条，已固化为 §2 ② 的必做步。
- 隔离栈数据全部在 `tellurion-next_next-pgdata`，`down -v` 即回到零；部署库不受影响。

## 7. 恢复旧栈

```bash
# 新栈与旧栈抢同一组宿主端口：先停新栈，再启旧栈
docker compose -p tellurion-next -f docker-compose.yml \
    -f deploy/compose/isolated-test.override.yml --profile full stop
# 旧栈（项目 tellurion，指向宿主部署库）仍存在，只是 stop
docker compose --profile full start
```
