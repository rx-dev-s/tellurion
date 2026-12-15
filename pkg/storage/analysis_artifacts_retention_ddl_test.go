package storage

// CORE-ANALYSISARTIFACT-RETENTION：分析产物 365 天保留期的 DDL 护栏。
//
// 无库：静态核对 Migration 088 的 created_at 索引确实进了生产迁移序列
// （allMigrationStatements），且是幂等的 CREATE INDEX IF NOT EXISTS。
// 有库的语义（到期删除 / 未到期保留 / 被引用保留 / 事务回滚 / 索引真实存在）
// 在 run_retention_integration_test.go（//go:build integration）。

import (
	"strings"
	"testing"
	"time"
)

func TestAnalysisArtifactRetentionIndexDDL(t *testing.T) {
	t.Parallel()

	joined := strings.Join(allMigrationStatements(), "\n")
	for _, want := range []string{
		"idx_run_analysis_artifacts_created_at",
		"ON quant.run_analysis_artifacts (created_at)",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("迁移序列缺 %q（Migration 088 没接进 allMigrationStatements？）", want)
		}
	}

	ddl := strings.Join(AnalysisArtifactsRetentionIndexDDL, "\n")
	if !strings.Contains(ddl, "CREATE INDEX IF NOT EXISTS") {
		t.Errorf("索引 DDL 必须幂等（CREATE INDEX IF NOT EXISTS），实际：%s", ddl)
	}
}

// TestSelectExpiredArtifacts 钉住 365 天保留期的判据：created_at **严格早于**
// cutoff 才算到期（恰在边界内保留，与 90 / 365 天档同口径）。真实清理与 dry-run
// 共用这一个纯函数；摘掉保留期判断（恒真 / 恒假）会在这里变红。
func TestSelectExpiredArtifacts(t *testing.T) {
	t.Parallel()

	cutoff := time.Date(2026, 11, 12, 0, 0, 0, 0, time.UTC)
	artifacts := []retentionArtifact{
		{kind: "expired", createdAt: cutoff.Add(-24 * time.Hour)},
		{kind: "boundary", createdAt: cutoff},                  // 恰在边界内 ⇒ 保留
		{kind: "fresh", createdAt: cutoff.Add(24 * time.Hour)}, // 未到期 ⇒ 保留
	}

	got := selectExpiredArtifacts(artifacts, cutoff)
	if len(got) != 1 || got[0].kind != "expired" {
		t.Fatalf("到期判定错：want 只挑出 expired，got %+v —— 保留期判断被摘掉或边界口径漂移", got)
	}
}
