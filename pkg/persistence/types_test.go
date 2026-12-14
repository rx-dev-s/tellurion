package persistence

// 冻结列集守卫（CORE-V2-P1A-DATA-VERSION-READSTATUS · ADR-043 D1/D2）。
//
// ADR-043 裁决：数据版本状态由 `data_version` 的内容指纹派生，**不落库**。
// 于是 `quant.run_provenance` 的列集必须是「显式变更才能变」的：任何新列
// （尤其 `data_version` / 状态列）都要先过 ADR-043 §7 的评审，而不是顺手加。
//
// 基线口径：ADR-043 冻结时是 14 列（Migration 056 的 `RunProvenanceSchemaDDL`）。
// 之后 V3 身份字段走独立迁移合法追加了 6 列 —— Migration 083（`definition_hash` /
// `definition_binding`）与 Migration 084（`protocol_hash` / `protocol_binding` /
// `universe_ref` / `label_ref`），合计 20。本守卫钉的是**当前列集**，不是当年的 14：
// 它要保证的是「列集变化必须是一次显式、可评审的改动」，以及「绝不会有
// `data_version` / 状态列混进来」。

import (
	"reflect"
	"strings"
	"testing"
)

// frozenRunProvenanceColumns 是 `RunProvenanceRecord` 的冻结字段数（= 列数）。
const frozenRunProvenanceColumns = 20

// frozenRunProvenanceColumnSet 是冻结列集的 json 名（列序也钉住：读面与
// `contracts/run` 的对齐依赖声明顺序）。
var frozenRunProvenanceColumnSet = []string{
	"run_id",
	"run_spec_hash",
	"dataset_snapshot_hash",
	"artifact_hash",
	"version_hash",
	"strategy_ref_input",
	"params_json",
	"params_hash",
	"seed",
	"kernel",
	"engine_version",
	"fill_timing",
	"risk_rules_hash",
	"definition_hash",
	"definition_binding",
	"protocol_hash",
	"protocol_binding",
	"universe_ref",
	"label_ref",
	"created_at",
}

// TestRunProvenanceRecordColumnSetFrozen 钉住列集不变，并禁止数据版本状态列。
func TestRunProvenanceRecordColumnSetFrozen(t *testing.T) {
	t.Parallel()

	typ := reflect.TypeOf(RunProvenanceRecord{})
	if got := typ.NumField(); got != frozenRunProvenanceColumns {
		t.Fatalf("RunProvenanceRecord 字段数 = %d，冻结值是 %d。新增 / 删除列必须先过 ADR-043 §7 评审，"+
			"并同批改本守卫与 docs/TASKS.md（ADR-043 D1：读面 15 键 / 表列集不承载数据版本状态）",
			got, frozenRunProvenanceColumns)
	}

	got := make([]string, 0, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		tag := strings.Split(f.Tag.Get("json"), ",")[0]
		got = append(got, tag)

		// 负断言：状态不进库（ADR-043 D2）——状态由消费者按 data_version 派生。
		if strings.Contains(tag, "data_version") {
			t.Fatalf("列 %q 把数据版本状态带进了留痕表：ADR-043 裁决状态不落库，由消费者按 data_version 内容指纹派生", tag)
		}
		if strings.HasSuffix(tag, "status") {
			t.Fatalf("列 %q 是 status 类列：留痕表不承载状态（ADR-043 D2）；结论轴在 run.backtest_results", tag)
		}
	}

	if len(got) != len(frozenRunProvenanceColumnSet) {
		t.Fatalf("列集长度 %d ≠ 冻结值 %d：%v", len(got), len(frozenRunProvenanceColumnSet), got)
	}
	for i, want := range frozenRunProvenanceColumnSet {
		if got[i] != want {
			t.Fatalf("列集第 %d 位 = %q，冻结值是 %q。列集与顺序都不许无评审漂移（ADR-043 D1）", i, got[i], want)
		}
	}
}
