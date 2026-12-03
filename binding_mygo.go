package main

// L3 mygo 薄绑定接入：把 dbcore.Value 适配为 bindingsmygo 的 CellValue，
// 网格展示文本委托给 bindingsmygo.MapCell（纯形状映射，无业务逻辑）。
//
// 这里只做「dbcore.Value → 中性单元格形状」的字段搬运与「展示文本」的调用，
// 不复制 bindings 的映射逻辑、不实现 SQL/分页/风险判定。值 → 文本的规则唯一
// 落在 bindingsmygo（见 bindings/README-layer.md 红线）。

import (
	"github.com/Ben-guanzhi/bindings/mygo"
	"github.com/Ben-guanzhi/dbcore"
)

// dbcoreValueToCellValue 把内核单元格值适配为 mygo 绑定的中性单元格形状。
// 字段按 ValueKind 一一搬运，绑定不感知引擎类型。
func dbcoreValueToCellValue(v dbcore.Value) bindingsmygo.CellValue {
	switch v.Kind {
	case dbcore.ValNull:
		return bindingsmygo.CellValue{Kind: "null"}
	case dbcore.ValInt:
		return bindingsmygo.CellValue{Kind: "int", Int: v.I}
	case dbcore.ValFloat:
		return bindingsmygo.CellValue{Kind: "float", Float: v.F}
	case dbcore.ValBool:
		return bindingsmygo.CellValue{Kind: "bool", Bool: v.Bool}
	case dbcore.ValDecimal:
		return bindingsmygo.CellValue{Kind: "decimal", String: v.S}
	case dbcore.ValBlob:
		return bindingsmygo.CellValue{Kind: "bytes", String: v.String()}
	case dbcore.ValTime:
		return bindingsmygo.CellValue{Kind: "time", String: v.String()}
	default:
		return bindingsmygo.CellValue{Kind: "string", String: v.S}
	}
}

// gridCellText 用 mygo 绑定把内核单元格值映射为网格展示文本。NULL 由绑定
// 判定（IsNull），产品层不再重复判断 NULL 语义。
func gridCellText(v dbcore.Value) string {
	return bindingsmygo.MapCell(dbcoreValueToCellValue(v)).Text
}
