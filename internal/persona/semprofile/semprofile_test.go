package semprofile

import "testing"

// TestMappingFromGeneratedShape 证明 FromSpecColumns 按 L0 最小集逐字段映射：
// 分级数值与 proto 枚举一致，策略 ID 只引用不解释。
func TestMappingFromGeneratedShape(t *testing.T) {
	cols := FromSpecColumns([]SpecColumnShape{
		{Schema: "app", Table: "users", Column: "email",
			Sensitivity: 3, MaskingPolicyId: "mask-email"},
		{Schema: "app", Table: "users", Column: "name",
			Sensitivity: 1, MaskingPolicyId: ""},
	})
	if len(cols) != 2 {
		t.Fatalf("columns = %d, want 2", len(cols))
	}
	if cols[0].Sensitivity != Confidential || cols[0].MaskingPolicyID != "mask-email" {
		t.Errorf("email = %+v", cols[0])
	}
	if cols[1].Sensitivity != Public || !cols[1].ConsistentWithMasking() {
		t.Errorf("name = %+v", cols[1])
	}
}

// TestEnumValuesMatchProto 钉死枚举取值与 L0 semantic.proto 的 0..4 一致。
// 这是跨产品一致性的数值基础——任何取值漂移都会被这里抓住。
func TestEnumValuesMatchProto(t *testing.T) {
	want := []struct {
		level SensitivityLevel
		num   int32
		name  string
	}{
		{Unspecified, 0, "UNSPECIFIED"},
		{Public, 1, "PUBLIC"},
		{Internal, 2, "INTERNAL"},
		{Confidential, 3, "CONFIDENTIAL"},
		{Restricted, 4, "RESTRICTED"},
	}
	for _, w := range want {
		if int32(w.level) != w.num {
			t.Errorf("%s = %d, want %d", w.name, w.level, w.num)
		}
		if !w.level.IsValid() {
			t.Errorf("%s should be valid", w.name)
		}
		if got := w.level.String(); got != w.name {
			t.Errorf("%s.String() = %q", w.name, got)
		}
	}
	if SensitivityLevel(5).IsValid() {
		t.Error("level 5 must be invalid (proto enum only defines 0..4)")
	}
}

// TestConsistencyMatchesConformanceFixture 对照 conformance/semantic.json 的
// semantic-masking-consistency 组逐项复检本包的判定逻辑。
func TestConsistencyMatchesConformanceFixture(t *testing.T) {
	cases := []struct {
		level SensitivityLevel
		pol   string
		want  bool
	}{
		{Restricted, "mask-email", true},
		{Confidential, "mask-card", true},
		{Restricted, "", false},
		{Confidential, "", false},
		{Public, "", true},
		{Internal, "passthrough", true},
	}
	for _, c := range cases {
		col := Column{Sensitivity: c.level, MaskingPolicyID: c.pol}
		if got := col.ConsistentWithMasking(); got != c.want {
			t.Errorf("level=%s policy=%q consistent=%v, want %v",
				c.level, c.pol, got, c.want)
		}
	}
}
