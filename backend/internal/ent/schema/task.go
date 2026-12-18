package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Task struct{ ent.Schema }

func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id"),
		field.Int("project_id"),
		field.String("title").NotEmpty(),
		field.Text("description").Optional(),
		field.Enum("status").Values("todo", "in_progress", "done").Default("todo"),
		field.Enum("priority").Values("low", "medium", "high").Default("medium"),
		field.Time("due_date").Optional().Nillable(),
		field.Int("assignee_id").Optional().Nillable(),
		field.Int("created_by").Optional(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("tasks").Field("tenant_id").Unique().Required(),
		edge.From("project", Project.Type).Ref("tasks").Field("project_id").Unique().Required(),
		edge.To("comments", Comment.Type),
		edge.To("attachments", Attachment.Type),
	}
}
func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "project_id"),
		index.Fields("tenant_id", "assignee_id"),
		index.Fields("tenant_id", "due_date"),
	}
}
