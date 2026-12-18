package main

import (
	"context"

	"github.com/aurex/projectsphere/pkg/jwt"
	"github.com/aurex/projectsphere/internal/ent"
	"github.com/aurex/projectsphere/internal/ent/user"
)

func seedAll(ctx context.Context, client *ent.Client) error {
	hash, err := jwt.HashPassword("Password123!")
	if err != nil {
		return err
	}
	tx, err := client.Tx(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	c := tx.Client()

	if _, err := c.User.Create().SetEmail("super@aurex.test").SetPasswordHash(hash).
		SetFullName("Super Admin").SetRole(user.RoleSuperAdmin).Save(ctx); err != nil {
		return err
	}

	acme, err := c.Tenant.Create().SetName("Acme Corp").SetSlug("acme").
		SetContactEmail("admin@acme.test").Save(ctx)
	if err != nil {
		return err
	}
	orgAdmin, err := c.User.Create().SetTenantID(acme.ID).SetEmail("admin@acme.test").
		SetPasswordHash(hash).SetFullName("Acme Admin").SetRole(user.RoleOrgAdmin).Save(ctx)
	if err != nil {
		return err
	}
	pm, err := c.User.Create().SetTenantID(acme.ID).SetEmail("pm@acme.test").
		SetPasswordHash(hash).SetFullName("Acme PM").SetRole(user.RoleProjectManager).Save(ctx)
	if err != nil {
		return err
	}
	dev, err := c.User.Create().SetTenantID(acme.ID).SetEmail("dev@acme.test").
		SetPasswordHash(hash).SetFullName("Acme Dev").SetRole(user.RoleTeamMember).Save(ctx)
	if err != nil {
		return err
	}

	p1, err := c.Project.Create().SetTenantID(acme.ID).SetName("Website Redesign").
		SetDescription("Revamp marketing site").SetManagerID(pm.ID).Save(ctx)
	if err != nil {
		return err
	}
	p2, err := c.Project.Create().SetTenantID(acme.ID).SetName("Mobile App").
		SetDescription("iOS + Android").SetManagerID(pm.ID).Save(ctx)
	if err != nil {
		return err
	}

	if _, err := c.Task.Create().SetTenantID(acme.ID).SetProjectID(p1.ID).SetTitle("Wireframes").
		SetStatus("done").SetPriority("high").SetAssigneeID(dev.ID).SetCreatedBy(orgAdmin.ID).Save(ctx); err != nil {
		return err
	}
	if _, err := c.Task.Create().SetTenantID(acme.ID).SetProjectID(p1.ID).SetTitle("Homepage build").
		SetStatus("in_progress").SetPriority("high").SetAssigneeID(dev.ID).SetCreatedBy(orgAdmin.ID).Save(ctx); err != nil {
		return err
	}
	if _, err := c.Task.Create().SetTenantID(acme.ID).SetProjectID(p2.ID).SetTitle("API contract").
		SetStatus("todo").SetPriority("medium").SetAssigneeID(pm.ID).SetCreatedBy(orgAdmin.ID).Save(ctx); err != nil {
		return err
	}

	globex, err := c.Tenant.Create().SetName("Globex Inc").SetSlug("globex").
		SetContactEmail("admin@globex.test").Save(ctx)
	if err != nil {
		return err
	}
	if _, err := c.User.Create().SetTenantID(globex.ID).SetEmail("admin@globex.test").
		SetPasswordHash(hash).SetFullName("Globex Admin").SetRole(user.RoleOrgAdmin).Save(ctx); err != nil {
		return err
	}

	return tx.Commit()
}
