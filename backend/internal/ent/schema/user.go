package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type User struct{ ent.Schema }

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int("tenant_id").Optional().Nillable(),
		field.String("email").Unique().NotEmpty(),
		field.String("password_hash").NotEmpty(),
		field.String("full_name").NotEmpty(),
		field.Enum("role").Values("super_admin", "org_admin", "project_manager", "team_member"),
		field.Bool("is_active").Default(true),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("users").Field("tenant_id").Unique(),
		edge.From("projects", Project.Type).Ref("members"),
	}
}
func (User) Indexes() []ent.Index {
	return []ent.Index{index.Fields("tenant_id", "role")}
}
