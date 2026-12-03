package schema

import (
	"github.com/Wei-Shaw/sub2api/ent/schema/mixins"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// FingerprintPromptTemplate 检测提示词模板（按用途分组的多版本记录）。
//
// 每次保存都是新增一行而非原地覆盖，同一 kind 下只有 active=true 的行生效，
// 便于管理员回溯与回滚。当前 kind 仅有 drawing（画图检测）。
type FingerprintPromptTemplate struct {
	ent.Schema
}

func (FingerprintPromptTemplate) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "fingerprint_prompt_templates"},
	}
}

func (FingerprintPromptTemplate) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.TimeMixin{},
	}
}

func (FingerprintPromptTemplate) Fields() []ent.Field {
	return []ent.Field{
		field.String("kind").
			MaxLen(32).
			Comment("模板用途：drawing（画图检测）"),
		field.String("name").
			MaxLen(200).
			Optional().
			Default("").
			Comment("版本备注（便于识别改了什么）"),
		field.Text("content").
			NotEmpty().
			Comment("提示词正文"),
		field.Int("version").
			Default(1).
			Comment("同 kind 内自增版本号"),
		field.Bool("active").
			Default(false).
			Comment("是否为当前启用版本（同 kind 内唯一）"),
		field.Int64("created_by").
			Optional().
			Default(0).
			Comment("修改人 user_id"),
	}
}

func (FingerprintPromptTemplate) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("kind", "active"),
		index.Fields("kind", "version"),
	}
}
