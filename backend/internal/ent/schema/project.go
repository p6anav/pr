package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Project struct{ ent.Schema }

func (Project) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id"),
		field.String("name").NotEmpty(),
		field.Text("description").Optional(),
		field.Enum("status").Values("active", "on_hold", "completed").Default("active"),
		field.Enum("priority").Values("low", "medium", "high").Default("medium"),
		field.Time("start_date").Optional().Nillable(),
		field.Time("end_date").Optional().Nillable(),
		field.Int("manager_id").Optional().Nillable(),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (Project) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("projects").Field("tenant_id").Unique().Required(),
		edge.To("tasks", Task.Type),
		edge.To("members", User.Type).Through("project_members", ProjectMember.Type),
	}
}
func (Project) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "status"),
		index.Fields("tenant_id", "name"),
	}
}
