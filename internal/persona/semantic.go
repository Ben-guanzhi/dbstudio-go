package persona

import (
	"dbstudio-go/internal/persona/semprofile"
)

// 本文件是 persona → L0 semantic profile 的**引用面**，遵循 v5 #11「增量引用、
// 迁移是映射不是掏空」：
//
//   - persona 的业务名、palette、快捷键、glyph、只读 SQL 判定等 UI 私有面保持
//     原样（见 palette.go / shortcuts.go / readonly.go / guard.go），一个字没搬走；
//   - 跨产品共享的敏感性分级 + 脱敏策略引用，委托给纯数据子包 semprofile，
//     其字段与 L0 proto/semantic.proto 的最小集逐字段对齐；
//   - 反向别名让调用方无需感知子包，同时 persona 对外仍然只有一个稳定入口。
//
// 守门：本文件不 import 任何 TestPersonaStaysPure 禁止的路径；semprofile 是纯
// 数据子包，也不碰 mygo/dbcore/keyring/store。

// SensitivityLevel 是 persona 看到的敏感性分级，别名到 L0 最小集映射层。
type SensitivityLevel = semprofile.SensitivityLevel

// 分级常量与 L0 enum 取值严格一致，供 persona 消费侧直接使用。
const (
	SensitivityUnspecified  = semprofile.Unspecified
	SensitivityPublic       = semprofile.Public
	SensitivityInternal     = semprofile.Internal
	SensitivityConfidential = semprofile.Confidential
	SensitivityRestricted   = semprofile.Restricted
)

// SemanticColumn 是 persona 消费的语义列最小集视图（分级 + 策略引用）。
// 业务名不在此结构体里——那是 persona 私有面，留在产品自己的配置中。
type SemanticColumn = semprofile.Column

// SemanticProfile 是 persona 消费的语义 profile 最小集视图。
type SemanticProfile = semprofile.Profile

// FromSpecColumns / FromSpecProfile 把生成产物形状的最小集数据映射到 persona
// 消费视图。spec 包发布 semantic 类型后，调用方直接传入 spec.SemanticColumn
// 切片即可（字段名同构），persona 侧零改动——这就是可逆映射：不用时删掉本文件
// 即回到 persona 本地配置，私有面毫发无损。
func FromSpecColumns(in []semprofile.SpecColumnShape) []SemanticColumn {
	return semprofile.FromSpecColumns(in)
}

// FromSpecProfile 映射整个 semantic profile。
func FromSpecProfile(p semprofile.SpecProfileShape) SemanticProfile {
	return semprofile.FromSpecProfile(p)
}

// MaskingConsistent 复检单列的「分级 → 策略引用」是否与 L0 规则自洽：
// CONFIDENTIAL/RESTRICTED 必须非空 maskingPolicyID；其余允许为空。
// 只检查引用存在性，不解析、不执行脱敏规则（宪法：不自造 masking）。
func MaskingConsistent(c SemanticColumn) bool {
	return c.ConsistentWithMasking()
}

// ProfileInconsistent 返回 profile 中第一条不一致的列；全通过返回 nil。
func ProfileInconsistent(p SemanticProfile) *SemanticColumn {
	return semprofile.ProfileInconsistent(p)
}
