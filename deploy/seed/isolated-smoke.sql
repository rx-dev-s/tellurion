-- 隔离栈冒烟夹具（V3 Round A 起栈前置，2026-12-18）────────────────────────
--
-- 用途：让「按当前 main 从零起隔离栈」能真跑通两条最小链路——
--   ① 一笔 event_kernel 回测（engine.authority_phase=k3_after 下的默认内核）；
--   ② 一笔手工单走完整风控链（流动性参与率裁剪 + A 股整手归一后 broker 接受）。
--
-- ⚠️ 归属：`market.*` 的 DDL 与写者都是 `tellurion-data`（本仓只读）。
--    本文件是**测试夹具、不构成数据归属证据**，不是 core 的写入路径，也不是第二份
--    建表真相：
--      - 不建表、不改 schema —— 表由 data-service 启动迁移创建；
--      - 只在 `market` schema 里 INSERT 行；日历/标的 `ON CONFLICT DO NOTHING`，
--        日线/板块映射 `ON CONFLICT DO UPDATE` 刷新为当前夹具口径（可重放，旧夹具库
--        也能从 volume=1,000,000 升到 65,743,697，并补齐 `visible_at`）。
--    core 的生产代码仍零 `INSERT INTO market.*`（护栏
--    `internal/repoguard:TestNoNewDirectPhysicalTableAccess` 只扫 .go，未放宽）。
--
-- ⚠️ 黑名单：本夹具**不灌**治理黑名单。出厂规则集（risk 的
--    `rule.SeedFactory`，四个 global 规则：position_sizing / regime / stop_loss /
--    take_profit）不含 `governance_blacklist` 族，快照不下发该族 ⇒ 黑名单门在
--    启动日志里如实记 `not_enabled`（另有 `tradability_check: not_configured`，
--    两者都不是「没有黑名单而放行」）。要演练名单门必须先在 tellurion-risk 侧
--    登记条目并下发该族（名单真相与审批面归 risk 仓），那是另一张单，不在本夹具
--    的范围里。
--
-- 用法（栈已 healthy 后）：
--   docker exec -i tellurion-next-pg-1 psql -U postgres -d tellurion \
--     -v ON_ERROR_STOP=1 -v anchor=2026-12-17 < deploy/seed/isolated-smoke.sql
--
-- 锚点 anchor 是「最后一个交易日」，默认 2026-12-17。手工单的参考价走
-- `GetLatestPrice`（now-5d 窗口）或参考价回看 30 天（risk_gate.go），所以
-- **锚点必须离执行日不超过 5 天**；跑得晚了就换锚点，并把回测请求的
-- start_date/end_date 一起前移（窗口见 docs/STACK-TEST-PREREQ.md §5.3）。
--
-- 数据口径（确定性，可复现）：
--   - 交易日历：anchor-150d .. anchor+45d 的工作日（SSE）。引擎的日历覆盖探测会向
--     start/end 两侧各探 30 个自然日（calendarCoverageProbeDays），所以日历必须比
--     回测窗口宽出至少 30 天，否则 409 `trading calendar does not cover ...`。
--   - 日线：anchor-110d .. anchor 的工作日，三只票；价格由行号确定性派生
--     （base × (1 + 0.002n + 0.05sin(n/5))），既有趋势也有波动，动量类策略能选出票。
--   - 成交量：三只票恒为 65,743,697（此前共享行情量级；旧夹具 1,000,000 会让
--     participation_cap=0.005 裁出 5,000，已是整百，触发不了整手归一）。
--     20 日中位 ADT = 65,743,697 ⇒ 裁剪上限 floor(65,743,697 × 0.005)
--     = floor(328,718.485) = 328,718 ⇒ 600000.SH 主板 100 股整手向下归一 = 328,700。
--     期望值全部可从本文件推出，见 docs/STACK-TEST-PREREQ.md §4.7 / §5.4。
--   - PIT 可见时刻（`visible_at`；data-service 读面按 `visible_at <= as_of` 过滤，
--     缺列/全 NULL 会让行情行被丢弃，区间内无可用行时 `/datasets/resolve` 500）：
--       · `market.ohlcv_daily_qfq`：每行 `visible_at` = trade_date 当日 15:00
--         Asia/Shanghai（日线收盘可见，与 `market.DailyVisibleAt` 一致）；
--       · `market.stock_sector_map`：`visible_at` = anchor-150d 00:00 Asia/Shanghai
--         （板块映射在夹具窗口起点即可见）。
--     交易日历（`market.trading_calendar`）与标的（`market.stocks`）不在 data 的
--     A 集 12 表内，schema 没有 `visible_at` 列，也不经过该 PIT 闸门，故不写该列。

\if :{?anchor}
\else
\set anchor 2026-12-17
\endif

BEGIN;

-- 1) 交易日历（market.trading_calendar；主键 trade_date，无交易所维度；
--    无 visible_at 列：非 A 集表，不经过 PIT 闸门）
INSERT INTO market.trading_calendar (trade_date, exchange, is_trading_day)
SELECT d::date, 'SSE', TRUE
FROM generate_series(
         :'anchor'::date - INTERVAL '150 days',
         :'anchor'::date + INTERVAL '45 days',
         INTERVAL '1 day') AS d
WHERE EXTRACT(ISODOW FROM d) BETWEEN 1 AND 5
ON CONFLICT (trade_date) DO NOTHING;

-- 2) 标的清单（market.stocks；动量策略的票池与读面都按 symbol 查；
--    无 visible_at 列：非 A 集表，不经过 PIT 闸门）
INSERT INTO market.stocks (symbol, name, exchange, industry, market_cap, list_date, status)
VALUES
    ('000001.SZ', '平安银行', 'SZSE', '银行',   2.4e11, DATE '1991-04-03', 'active'),
    ('000002.SZ', '万科A',   'SZSE', '房地产', 8.0e10, DATE '1991-01-29', 'active'),
    ('600000.SH', '浦发银行', 'SSE',  '银行',   2.9e11, DATE '1999-11-10', 'active')
ON CONFLICT (symbol) DO NOTHING;

-- 3) 板块映射（market.stock_sector_map；表达式层的 sector 字段可用性探测读它）
--    A 集表带 `visible_at`（PIT 必需）；映射在夹具窗口起点（anchor-150d）即可见。
INSERT INTO market.stock_sector_map (symbol, sector_code, sector_name, visible_at)
VALUES
    ('000001.SZ', 'BK0475', '银行',       (:'anchor'::date - INTERVAL '150 days') AT TIME ZONE 'Asia/Shanghai'),
    ('000002.SZ', 'BK0451', '房地产开发', (:'anchor'::date - INTERVAL '150 days') AT TIME ZONE 'Asia/Shanghai'),
    ('600000.SH', 'BK0475', '银行',       (:'anchor'::date - INTERVAL '150 days') AT TIME ZONE 'Asia/Shanghai')
ON CONFLICT (symbol, sector_code) DO UPDATE
SET sector_name = EXCLUDED.sector_name,
    visible_at = EXCLUDED.visible_at;

-- 4) 日线（market.ohlcv_daily_qfq；唯一进回测的 qfq 口径）
--    先按「交易日 × 标的」生成笛卡尔积，再用行号派生确定性价格。
WITH days AS (
    SELECT d::date AS trade_date,
           ROW_NUMBER() OVER (ORDER BY d) AS n
    FROM generate_series(
             :'anchor'::date - INTERVAL '110 days',
             :'anchor'::date,
             INTERVAL '1 day') AS d
    WHERE EXTRACT(ISODOW FROM d) BETWEEN 1 AND 5
),
symbols (symbol, base) AS (
    VALUES ('000001.SZ', 10.0::double precision),
           ('000002.SZ', 20.0::double precision),
           ('600000.SH', 8.0::double precision)
),
priced AS (
    SELECT s.symbol,
           d.trade_date,
           s.base * (1 + 0.002 * d.n + 0.05 * sin(d.n / 5.0)) AS close
    FROM days d CROSS JOIN symbols s
)
INSERT INTO market.ohlcv_daily_qfq
    (symbol, trade_date, open, high, low, close, volume, turnover, trade_days, visible_at)
SELECT symbol,
       trade_date,
       close * 0.995,
       close * 1.010,
       close * 0.990,
       close,
       65743697,
       close * 65743697,
       0,
       ((trade_date::timestamp + INTERVAL '15 hours') AT TIME ZONE 'Asia/Shanghai')
FROM priced
ON CONFLICT (symbol, trade_date) DO UPDATE
SET open = EXCLUDED.open,
    high = EXCLUDED.high,
    low = EXCLUDED.low,
    close = EXCLUDED.close,
    volume = EXCLUDED.volume,
    turnover = EXCLUDED.turnover,
    trade_days = EXCLUDED.trade_days,
    visible_at = EXCLUDED.visible_at;

COMMIT;

-- 自检（人工核对行数；0 行说明 schema/表没建好，先看 data-service 启动日志；
-- `*_visible_at_null` 必须为 0，否则 data-service 的 PIT 读面会丢行）
SELECT 'trading_calendar' AS fixture, COUNT(*) AS rows
FROM market.trading_calendar
WHERE trade_date BETWEEN :'anchor'::date - INTERVAL '150 days' AND :'anchor'::date + INTERVAL '45 days'
UNION ALL
SELECT 'ohlcv_daily_qfq', COUNT(*)
FROM market.ohlcv_daily_qfq
WHERE trade_date BETWEEN :'anchor'::date - INTERVAL '110 days' AND :'anchor'::date
UNION ALL
SELECT 'ohlcv_daily_qfq_visible_at_null', COUNT(*)
FROM market.ohlcv_daily_qfq
WHERE trade_date BETWEEN :'anchor'::date - INTERVAL '110 days' AND :'anchor'::date
  AND visible_at IS NULL
UNION ALL
SELECT 'stocks', COUNT(*) FROM market.stocks
WHERE symbol IN ('000001.SZ', '000002.SZ', '600000.SH')
UNION ALL
SELECT 'stock_sector_map_visible_at_null', COUNT(*)
FROM market.stock_sector_map
WHERE symbol IN ('000001.SZ', '000002.SZ', '600000.SH')
  AND visible_at IS NULL;
