package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type AuditLog struct{ ent.Schema }

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id").Optional(),
		field.Int("actor_id").Optional(),
		field.String("action").NotEmpty(),
		field.String("entity").NotEmpty(),
		field.Int("entity_id").Optional(),
		field.JSON("meta", map[string]any{}).Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}
func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "created_at")}
}
