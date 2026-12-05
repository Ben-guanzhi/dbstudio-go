// Package semprofile 是 dbstudio persona 消费 L0 semantic profile 的**纯数据映射层**。
//
// 涉及层级：L4 产品（dbstudio）→ L0 契约（workspace-spec/proto/semantic.proto）。
// 语义集严格遵循 v4 RFC 裁定的**最小集**：只有敏感性分级 + 脱敏策略引用，
// 不含业务名/同义词——那是 persona 的私有面，不进本包（诚实铁律）。
//
// 为什么是本地镜像类型而不是直接 import 生成产物：
//   - 生成产物的 semantic 类型目前只在 workspace-spec 工作树（未发布 tag）里；
//     公开的 github.com/Ben-guanzhi/workspace-spec/gen/go/spec 最新已发布版
//     (v0.5.0) 不含 SemanticProfile/SensitivityLevel。dbstudio 若加对该模块的
//     结构性 import，GOWORK=off 的 single-repo 构建会因为拉不到 semantic 类型
//     而失败（本任务要求 GOWORK=off 验证）。
//   - 本包按 L0 proto 的字段语义**逐字段镜像**最小集，作为可逆的映射层：
//     契约产物发布后，FromSpecColumns 一行适配器即可把生成类型喂进来，
//     persona 侧的消费代码零改动。回滚时停用本包，persona 私有面完好无损。
//
// 守门：本包在 persona 的子目录，是独立 Go 包，不会被 TestPersonaStaysPure
// 的 `filepath.Glob("*.go")` 扫描到；即便如此，它也不 import 任何被禁路径
// （mygo / dbcore 私有 / keyring / store），保持纯数据。
package semprofile

import "fmt"

// SensitivityLevel 对应 L0 enum SensitivityLevel（UNSPECIFIED/PUBLIC/INTERNAL/
// CONFIDENTIAL/RESTRICTED），取值与 proto 定义严格一致（0..4）。
type SensitivityLevel int32

const (
	Unspecified  SensitivityLevel = 0
	Public       SensitivityLevel = 1
	Internal     SensitivityLevel = 2
	Confidential SensitivityLevel = 3
	Restricted   SensitivityLevel = 4
)

// Column 对应 L0 message SemanticColumn 的最小集字段：schema/table/column/
// sensitivity/masking_policy_id。不含业务名/同义词（v4 RFC 最小集裁定）。
type Column struct {
	Schema          string
	Table           string
	Column          string
	Sensitivity     SensitivityLevel
	MaskingPolicyID string
}

// Profile 对应 L0 message SemanticProfile 的最小集字段：profile_id/version/
// columns/source。source 是迁移溯源（例：dbstudio.persona）。
type Profile struct {
	ProfileID string
	Version   int32
	Columns   []Column
	Source    string
}

// SpecColumnShape 是生成产物 SemanticColumn 的字段级镜像，用于 FromSpecColumns
// 的入参类型约束。任何具有同名字段的类型（包括生成的 spec.SemanticColumn、
// 本地 Column）都能直接传入。
type SpecColumnShape struct {
	Schema          string
	Table           string
	Column          string
	Sensitivity     int32
	MaskingPolicyId string
}

// FromSpecColumns 把一组符合生成产物字段形状的最小集列映射成本地 Column。
// 这是 persona 增量引用的入口：调用方把自己的 spec.SemanticColumn 切片（或任何
// 同构切片）传进来，得到 dbstudio 消费侧使用的纯数据。
//
// 映射是双向语义等价的：SensitivityLevel 直接按 proto 数值透传，不改分级、
// 不补规则；masking_policy_id 只引用、不解释（宪法：semantic 不自造脱敏规则）。
func FromSpecColumns(in []SpecColumnShape) []Column {
	out := make([]Column, len(in))
	for i, c := range in {
		out[i] = Column{
			Schema:          c.Schema,
			Table:           c.Table,
			Column:          c.Column,
			Sensitivity:     SensitivityLevel(c.Sensitivity),
			MaskingPolicyID: c.MaskingPolicyId,
		}
	}
	return out
}

// SpecProfileShape 是生成产物 SemanticProfile 的字段级镜像，供 FromSpecProfile 使用。
type SpecProfileShape struct {
	ProfileId string
	Version   int32
	Columns   []SpecColumnShape
	Source    string
}

// FromSpecProfile 映射整个 semantic profile；source 保留迁移溯源信息。
func FromSpecProfile(p SpecProfileShape) Profile {
	return Profile{
		ProfileID: p.ProfileId,
		Version:   p.Version,
		Columns:   FromSpecColumns(p.Columns),
		Source:    p.Source,
	}
}

// IsValid 报告该分级是否落在 L0 enum 的合法取值内（0..4）。UNSPECIFIED 合法
// （proto 默认值），但不应作为显式分级出现在产品配置里；是否拒绝由调用方决定。
func (s SensitivityLevel) IsValid() bool {
	return s >= Unspecified && s <= Restricted
}

// String 返回与 conformance fixture（semantic.json）一致的枚举名，便于日志与
// 诊断复用同一词汇表（PUBLIC/INTERNAL/CONFIDENTIAL/RESTRICTED）。
func (s SensitivityLevel) String() string {
	switch s {
	case Unspecified:
		return "UNSPECIFIED"
	case Public:
		return "PUBLIC"
	case Internal:
		return "INTERNAL"
	case Confidential:
		return "CONFIDENTIAL"
	case Restricted:
		return "RESTRICTED"
	default:
		return fmt.Sprintf("SensitivityLevel(%d)", int32(s))
	}
}

// NeedsMaskingPolicy 报告该分级是否**必须**引用非空 masking_policy_id。
// 规则来自 L0 契约语义.proto 的 SemanticMaskingCheck 注释与 conformance fixture：
// CONFIDENTIAL / RESTRICTED 必须有非空策略引用；PUBLIC / INTERNAL 允许为空。
// 这是「semantic 分级不得与内核 masking 规则冲突」在产品侧的机械复检。
func (s SensitivityLevel) NeedsMaskingPolicy() bool {
	return s == Confidential || s == Restricted
}

// ConsistentWithMasking 按 L0 规则复检「分级 + 策略引用」是否自洽：
//   - RESTRICTED / CONFIDENTIAL：maskingPolicyID 非空才一致；
//   - PUBLIC / INTERNAL / UNSPECIFIED：为空或任意策略均可。
//
// 本函数只检查「引用是否存在」，不解析也不执行脱敏规则（宪法：不自造 masking）。
func (c Column) ConsistentWithMasking() bool {
	if c.Sensitivity.NeedsMaskingPolicy() {
		return c.MaskingPolicyID != ""
	}
	return true
}

// ProfileInconsistent 返回 profile 中第一条违反 masking 一致性规则的列；
// 全通过返回 nil。给产品启动时的语义自检用，不产生 UI 行为。
func ProfileInconsistent(p Profile) *Column {
	for i := range p.Columns {
		if !p.Columns[i].ConsistentWithMasking() {
			return &p.Columns[i]
		}
	}
	return nil
}

// ColumnKey 返回列的稳定标识 schema.table.column，用于跨产品（dbstudio /
// web 线 / agent）按同一列对拍分级。纯字符串，不含 UI 私有面。
func (c Column) ColumnKey() string {
	return c.Schema + "." + c.Table + "." + c.Column
}
