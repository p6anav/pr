package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Attachment struct{ ent.Schema }

func (Attachment) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id"),
		field.Int("task_id"),
		field.Int("uploaded_by"),
		field.String("filename").NotEmpty(),
		field.String("stored_name").NotEmpty(),
		field.String("mime").Optional(),
		field.Int("size").Default(0),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}
func (Attachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).Ref("attachments").Field("task_id").Unique().Required(),
	}
}
func (Attachment) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "task_id")}
}
