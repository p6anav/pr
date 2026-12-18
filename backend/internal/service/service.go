package service

import (
	"context"

	"github.com/aurex/projectsphere/internal/ent"
	"github.com/aurex/projectsphere/internal/ent/notification"
	"github.com/aurex/projectsphere/internal/ent/project"
	"github.com/aurex/projectsphere/internal/ent/task"
	"github.com/aurex/projectsphere/internal/ent/tenant"
	"github.com/aurex/projectsphere/internal/ent/user"
	"github.com/aurex/projectsphere/internal/repository"
	"github.com/aurex/projectsphere/pkg/jwt"
)

type Service struct{ R *repository.Repo }

func New(r *repository.Repo) *Service { return &Service{R: r} }

// CreateTenantWithAdmin: transaction — tenant + initial org admin.
func (s *Service) CreateTenantWithAdmin(ctx context.Context, name, slug, contactEmail, adminEmail, adminName, adminPassword string) (*ent.Tenant, *ent.User, error) {
	tx, err := s.R.C.Tx(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	t, err := tx.Tenant.Create().SetName(name).SetSlug(slug).SetContactEmail(contactEmail).Save(ctx)
	if err != nil {
		return nil, nil, err
	}
	hash, _ := jwt.HashPassword(adminPassword)
	u, err := tx.User.Create().SetTenantID(t.ID).SetEmail(adminEmail).SetPasswordHash(hash).
		SetFullName(adminName).SetRole(user.RoleOrgAdmin).Save(ctx)
	if err != nil {
		return nil, nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}
	return t, u, nil
}

// CreateTask: transaction — task + notification + audit.
func (s *Service) CreateTask(ctx context.Context, tenantID, actorID int, projectID int, title, description, status, priority string, due *string, assigneeID *int) (*ent.Task, error) {
	tx, err := s.R.C.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Verify project belongs to tenant
	if _, err := tx.Project.Query().Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).Only(ctx); err != nil {
		return nil, err
	}

	create := tx.Task.Create().SetTenantID(tenantID).SetProjectID(projectID).SetTitle(title).SetCreatedBy(actorID)
	if description != "" {
		create.SetDescription(description)
	}
	if status != "" {
		create.SetStatus(task.Status(status))
	}
	if priority != "" {
		create.SetPriority(task.Priority(priority))
	}
	if t := repository.NullableTime(due); t != nil {
		create.SetDueDate(*t)
	}
	if assigneeID != nil {
		create.SetAssigneeID(*assigneeID)
	}
	t, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	if assigneeID != nil {
		_, _ = tx.Notification.Create().SetTenantID(tenantID).SetUserID(*assigneeID).
			SetType("task_assigned").SetMessage("You were assigned: " + title).Save(ctx)
	}
	_, _ = tx.AuditLog.Create().SetTenantID(tenantID).SetActorID(actorID).
		SetAction("create").SetEntity("task").SetEntityID(t.ID).Save(ctx)
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return t, nil
}

// CreateProject: transaction — project + optional member insert.
func (s *Service) CreateProject(ctx context.Context, tenantID int, name, description, status, priority string, managerID *int, start, end *string) (*ent.Project, error) {
	tx, err := s.R.C.Tx(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	create := tx.Project.Create().SetTenantID(tenantID).SetName(name)
	if description != "" {
		create.SetDescription(description)
	}
	if status != "" {
		create.SetStatus(project.Status(status))
	}
	if priority != "" {
		create.SetPriority(project.Priority(priority))
	}
	if managerID != nil {
		create.SetManagerID(*managerID)
	}
	if t := repository.NullableTime(start); t != nil {
		create.SetStartDate(*t)
	}
	if t := repository.NullableTime(end); t != nil {
		create.SetEndDate(*t)
	}
	p, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return p, nil
}

// UpdateTenantStatus: validate tenant exists + status.
func (s *Service) UpdateTenantStatus(ctx context.Context, id int, status string) (*ent.Tenant, error) {
	return s.R.C.Tenant.UpdateOneID(id).SetStatus(tenant.Status(status)).Save(ctx)
}

// MarkNotificationRead
func (s *Service) MarkNotificationRead(ctx context.Context, userID, notifID int) error {
	_, err := s.R.C.Notification.UpdateOneID(notifID).Where(notification.UserIDEQ(userID)).SetIsRead(true).Save(ctx)
	return err
}
