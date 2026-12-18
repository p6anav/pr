package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Notification struct{ ent.Schema }

func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id"),
		field.Int("user_id"),
		field.String("type").NotEmpty(),
		field.Text("message").NotEmpty(),
		field.Bool("is_read").Default(false),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}
func (Notification) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "user_id", "is_read")}
}
