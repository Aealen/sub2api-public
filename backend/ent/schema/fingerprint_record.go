package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// FingerprintRecord 用户指纹检测记录（一次检测一行）。
//
// 只保存检测摘要与完整分析结果快照，供用户在「指纹检测」页回看历史；
// 不保存任何模型回复原文与凭据。
type FingerprintRecord struct {
	ent.Schema
}

func (FingerprintRecord) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "fingerprint_records"},
	}
}

func (FingerprintRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("user_id").
			Comment("发起检测的用户"),
		field.Int64("api_key_id").
			Optional().
			Nillable().
			Comment("使用的 API 密钥 id（前端提交，可为空）"),
		field.String("api_key_name").
			Optional().
			Default("").
			Comment("密钥名称快照（便于列表展示）"),
		field.String("model").
			Comment("请求检测的模型"),
		field.String("kind").
			Default("fingerprint").
			Comment("检测类型：fingerprint（指纹检测）| drawing（画图检测）"),
		field.String("prediction").
			Optional().
			Default("").
			Comment("指纹判定最相似模型 id"),
		field.String("prediction_name").
			Optional().
			Default("").
			Comment("指纹判定最相似模型展示名"),
		field.String("family_prediction").
			Optional().
			Default("").
			Comment("判定所属模型族"),
		field.String("decision").
			Comment("分析结论：scored/partial/unscorable/not_model"),
		field.Float("probability").
			Optional().
			Nillable().
			Comment("封闭集概率（仅 scored 且校准匹配时有值）"),
		field.Int("used_outputs").
			Default(0).
			Comment("有效样本数"),
		field.Int("total_outputs").
			Default(0).
			Comment("提交样本数"),
		field.JSON("result", map[string]any{}).
			Optional().
			Comment("完整分析结果快照（候选排名、诊断等）"),
		field.Time("created_at").
			Immutable().
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (FingerprintRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "created_at"),
		index.Fields("created_at"),
	}
}
