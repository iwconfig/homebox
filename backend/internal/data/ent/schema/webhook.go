package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/sysadminsmedia/homebox/backend/internal/data/ent/schema/mixins"
)

type Webhook struct {
	ent.Schema
}

func (Webhook) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mixins.BaseMixin{},
		GroupMixin{
			ref:   "webhooks",
			field: "group_id",
		},
		UserMixin{
			ref:   "webhooks",
			field: "user_id",
		},
	}
}

func (Webhook) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			MaxLen(255).
			NotEmpty(),
		field.String("url").
			MaxLen(2083).
			NotEmpty(),
		field.Strings("events").
			Default([]string{}),
		field.Bool("is_active").
			Default(true),
		field.String("secret").
			MaxLen(255).
			Optional(),
	}
}

func (Webhook) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id"),
		index.Fields("user_id", "is_active"),
		index.Fields("group_id"),
		index.Fields("group_id", "is_active"),
	}
}
