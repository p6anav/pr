package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type ProjectMember struct{ ent.Schema }

func (ProjectMember) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id"),
		field.Int("project_id"),
		field.Int("user_id"),
		field.Time("joined_at").Default(time.Now).Immutable(),
	}
}
func (ProjectMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("project", Project.Type).Field("project_id").Unique().Required(),
		edge.To("user", User.Type).Field("user_id").Unique().Required(),
	}
}
func (ProjectMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("project_id", "user_id").Unique(),
		index.Fields("tenant_id", "project_id"),
	}
}
