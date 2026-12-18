package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Comment struct{ ent.Schema }

func (Comment) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id"),
		field.Int("task_id"),
		field.Int("author_id"),
		field.Text("body").NotEmpty(),
		field.Time("created_at").Default(time.Now).Immutable(),
	}
}
func (Comment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("task", Task.Type).Ref("comments").Field("task_id").Unique().Required(),
	}
}
func (Comment) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "task_id")}
}
