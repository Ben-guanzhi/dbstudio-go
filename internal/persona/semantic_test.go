package persona

import (
	"testing"

	"dbstudio-go/internal/persona/semprofile"
)

// TestSemanticProfileMapping 证明 persona 能正确消费 L0 semantic profile 的
// 最小集数据：同一列的敏感性分级 + 脱敏策略引用被逐字段映射，不丢语义、
// 不补业务名（诚实铁律：v4 裁定只有分级 + 策略引用）。
func TestSemanticProfileMapping(t *testing.T) {
	in := semprofile.SpecProfileShape{
		ProfileId: "dbstudio.persona",
		Version:   1,
		Source:    "dbstudio.persona",
		Columns: []semprofile.SpecColumnShape{
			{Schema: "app", Table: "users", Column: "email",
				Sensitivity: int32(semprofile.Confidential), MaskingPolicyId: "mask-email"},
			{Schema: "app", Table: "orders", Column: "total",
				Sensitivity: int32(semprofile.Public), MaskingPolicyId: ""},
		},
	}
	p := FromSpecProfile(in)

	if p.ProfileID != "dbstudio.persona" || p.Version != 1 || p.Source != "dbstudio.persona" {
		t.Fatalf("profile metadata lost: %+v", p)
	}
	if len(p.Columns) != 2 {
		t.Fatalf("columns = %d, want 2", len(p.Columns))
	}
	email := p.Columns[0]
	if email.ColumnKey() != "app.users.email" {
		t.Errorf("ColumnKey = %q", email.ColumnKey())
	}
	if email.Sensitivity != SensitivityConfidential || email.MaskingPolicyID != "mask-email" {
		t.Errorf("email mapping = %+v", email)
	}
	if email.Sensitivity.String() != "CONFIDENTIAL" {
		t.Errorf("level name = %q, want CONFIDENTIAL", email.Sensitivity.String())
	}
}

// TestCrossProductSensitivityConsistency 是 v5 #11 的跨产品分级一致性用例：
// 同一列 (schema.table.column) 在 semantic profile 里的分级必须被各产品
// 一致消费——这里用两个独立构造的 profile（模拟旗舰线 / web 线各自持有的
// 副本）证明映射后同一列得到同一分级与策略引用。
func TestCrossProductSensitivityConsistency(t *testing.T) {
	key := "crm.customers.ssn"

	// 产品 A（dbstudio 旗舰线）：从 spec 形状映射。
	flagship := FromSpecColumns([]semprofile.SpecColumnShape{
		{Schema: "crm", Table: "customers", Column: "ssn",
			Sensitivity: int32(semprofile.Restricted), MaskingPolicyId: "mask-ssn"},
	})
	// 产品 B（web 线）：用本地 Column 直接构造，走同一套人格消费面。
	web := []SemanticColumn{{
		Schema: "crm", Table: "customers", Column: "ssn",
		Sensitivity: SensitivityRestricted, MaskingPolicyID: "mask-ssn",
	}}

	if len(flagship) != 1 || len(web) != 1 {
		t.Fatalf("bad fixture lengths: %d / %d", len(flagship), len(web))
	}
	a, b := flagship[0], web[0]
	if a.ColumnKey() != key || b.ColumnKey() != key {
		t.Fatalf("column keys differ: %q / %q", a.ColumnKey(), b.ColumnKey())
	}
	if a.Sensitivity != b.Sensitivity || a.MaskingPolicyID != b.MaskingPolicyID {
		t.Errorf("cross-product drift: flagship=%+v web=%+v", a, b)
	}
	if !MaskingConsistent(a) || !MaskingConsistent(b) {
		t.Error("RESTRICTED column must carry a non-empty masking policy in both products")
	}
}

// TestMaskingConsistencyRules 钉死 L0 的 masking 复检规则，与
// workspace-spec/conformance/semantic.json 的 fixture 逐项对齐：
// CONFIDENTIAL/RESTRICTED 无策略 → 不一致；PUBLIC/INTERNAL 无策略 → 一致。
func TestMaskingConsistencyRules(t *testing.T) {
	cases := []struct {
		name         string
		level        SensitivityLevel
		policy       string
		want         bool
		wantNeedsRef bool
	}{
		{"restricted-with-policy", SensitivityRestricted, "mask-email", true, true},
		{"confidential-with-policy", SensitivityConfidential, "mask-card", true, true},
		{"restricted-without-policy", SensitivityRestricted, "", false, true},
		{"confidential-without-policy", SensitivityConfidential, "", false, true},
		{"public-no-policy-ok", SensitivityPublic, "", true, false},
		{"internal-passthrough-ok", SensitivityInternal, "passthrough", true, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			col := SemanticColumn{
				Schema: "s", Table: "t", Column: "c",
				Sensitivity: c.level, MaskingPolicyID: c.policy,
			}
			if got := MaskingConsistent(col); got != c.want {
				t.Errorf("MaskingConsistent(%s,%q) = %v, want %v",
					c.level, c.policy, got, c.want)
			}
			if got := c.level.NeedsMaskingPolicy(); got != c.wantNeedsRef {
				t.Errorf("NeedsMaskingPolicy(%s) = %v, want %v",
					c.level, got, c.wantNeedsRef)
			}
		})
	}

	// Profile 级自检：第一条不一致的列必须被定位出来。
	p := SemanticProfile{ProfileID: "test", Version: 1, Source: "dbstudio.persona",
		Columns: []SemanticColumn{
			{Schema: "s", Table: "t", Column: "ok", Sensitivity: SensitivityPublic},
			{Schema: "s", Table: "t", Column: "bad", Sensitivity: SensitivityRestricted},
		}}
	bad := ProfileInconsistent(p)
	if bad == nil || bad.Column != "bad" {
		t.Errorf("ProfileInconsistent = %+v, want column bad", bad)
	}
}

// TestSemanticMappingIsReversible 证明「迁移是映射，可逆回 persona 本地配置」：
// 本地 Column 经 FromSpecColumns 的镜像形状往返后逐字段相等，业务名/UI 私有面
// 不受影响（palette/shortcuts/glyph 仍由 persona 本地持有）。
func TestSemanticMappingIsReversible(t *testing.T) {
	original := []SemanticColumn{
		{Schema: "hr", Table: "emp", Column: "salary",
			Sensitivity: SensitivityConfidential, MaskingPolicyID: "mask-salary"},
		{Schema: "hr", Table: "emp", Column: "dept",
			Sensitivity: SensitivityInternal, MaskingPolicyID: ""},
	}
	shape := make([]semprofile.SpecColumnShape, len(original))
	for i, c := range original {
		shape[i] = semprofile.SpecColumnShape{
			Schema: c.Schema, Table: c.Table, Column: c.Column,
			Sensitivity: int32(c.Sensitivity), MaskingPolicyId: c.MaskingPolicyID,
		}
	}
	roundTrip := FromSpecColumns(shape)
	if len(roundTrip) != len(original) {
		t.Fatalf("round-trip length = %d, want %d", len(roundTrip), len(original))
	}
	for i := range original {
		if roundTrip[i] != original[i] {
			t.Errorf("round-trip[%d] = %+v, want %+v", i, roundTrip[i], original[i])
		}
	}

	// persona 私有面完好：业务名/UI 数据仍在本地，未被 semantic 接管。
	if len(Palette) != 6 || len(WorkbenchShortcuts) != 9 || ConnDot != "■" {
		t.Error("persona private surface (palette/shortcuts/glyph) was hollowed out")
	}
}
