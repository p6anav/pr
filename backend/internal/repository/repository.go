package repository

import (
	"context"
	"time"

	"github.com/aurex/projectsphere/internal/ent"
	"github.com/aurex/projectsphere/internal/ent/auditlog"
	"github.com/aurex/projectsphere/internal/ent/comment"
	"github.com/aurex/projectsphere/internal/ent/notification"
	"github.com/aurex/projectsphere/internal/ent/project"
	"github.com/aurex/projectsphere/internal/ent/projectmember"
	"github.com/aurex/projectsphere/internal/ent/task"
	"github.com/aurex/projectsphere/internal/ent/tenant"
	"github.com/aurex/projectsphere/internal/ent/user"
)

type Repo struct{ C *ent.Client }

func New(c *ent.Client) *Repo { return &Repo{C: c} }

// ---- Users ----
func (r *Repo) FindUserByEmail(ctx context.Context, email string) (*ent.User, error) {
	return r.C.User.Query().Where(user.EmailEQ(email)).Only(ctx)
}
func (r *Repo) FindUserByID(ctx context.Context, id int) (*ent.User, error) {
	return r.C.User.Get(ctx, id)
}
func (r *Repo) ListUsers(ctx context.Context, tenantID, page, size int, q, role string) ([]*ent.User, int, error) {
	query := r.C.User.Query().Where(user.TenantIDEQ(tenantID))
	if role != "" {
		query = query.Where(user.RoleEQ(user.Role(role)))
	}
	if q != "" {
		query = query.Where(user.Or(user.EmailContains(q), user.FullNameContains(q)))
	}
	total, _ := query.Count(ctx)
	items, err := query.Offset((page - 1) * size).Limit(size).Order(ent.Desc(user.FieldCreatedAt)).All(ctx)
	return items, total, err
}

// ---- Tenants ----
func (r *Repo) ListTenants(ctx context.Context, page, size int, q, status string) ([]*ent.Tenant, int, error) {
	query := r.C.Tenant.Query()
	if status != "" {
		query = query.Where(tenant.StatusEQ(tenant.Status(status)))
	}
	if q != "" {
		query = query.Where(tenant.Or(tenant.NameContains(q), tenant.SlugContains(q)))
	}
	total, _ := query.Count(ctx)
	items, err := query.Offset((page - 1) * size).Limit(size).Order(ent.Desc(tenant.FieldCreatedAt)).All(ctx)
	return items, total, err
}

// ---- Projects ----
func (r *Repo) ListProjects(ctx context.Context, tenantID, page, size int, q, status, sort string) ([]*ent.Project, int, error) {
	query := r.C.Project.Query().Where(project.TenantIDEQ(tenantID))
	if status != "" {
		query = query.Where(project.StatusEQ(project.Status(status)))
	}
	if q != "" {
		query = query.Where(project.NameContains(q))
	}
	total, _ := query.Count(ctx)
	query = applyProjectSort(query, sort)
	items, err := query.Offset((page - 1) * size).Limit(size).All(ctx)
	return items, total, err
}

func applyProjectSort(q *ent.ProjectQuery, sort string) *ent.ProjectQuery {
	switch sort {
	case "name":
		return q.Order(ent.Asc(project.FieldName))
	case "-name":
		return q.Order(ent.Desc(project.FieldName))
	case "created_at":
		return q.Order(ent.Asc(project.FieldCreatedAt))
	default:
		return q.Order(ent.Desc(project.FieldCreatedAt))
	}
}

// ---- Tasks ----
func (r *Repo) ListTasks(ctx context.Context, tenantID, page, size int, q, status, sort string, projectID, assigneeID int) ([]*ent.Task, int, error) {
	query := r.C.Task.Query().Where(task.TenantIDEQ(tenantID))
	if status != "" {
		query = query.Where(task.StatusEQ(task.Status(status)))
	}
	if q != "" {
		query = query.Where(task.TitleContains(q))
	}
	if projectID > 0 {
		query = query.Where(task.ProjectIDEQ(projectID))
	}
	if assigneeID > 0 {
		query = query.Where(task.AssigneeIDEQ(assigneeID))
	}
	total, _ := query.Count(ctx)
	query = applyTaskSort(query, sort)
	items, err := query.Offset((page - 1) * size).Limit(size).All(ctx)
	return items, total, err
}

func applyTaskSort(q *ent.TaskQuery, sort string) *ent.TaskQuery {
	switch sort {
	case "title":
		return q.Order(ent.Asc(task.FieldTitle))
	case "-title":
		return q.Order(ent.Desc(task.FieldTitle))
	case "due_date":
		return q.Order(ent.Asc(task.FieldDueDate))
	case "priority":
		return q.Order(ent.Desc(task.FieldPriority))
	default:
		return q.Order(ent.Desc(task.FieldCreatedAt))
	}
}

// ---- Comments / Attachments ----
func (r *Repo) ListComments(ctx context.Context, tenantID, taskID int) ([]*ent.Comment, error) {
	return r.C.Comment.Query().Where(comment.TenantIDEQ(tenantID), comment.TaskIDEQ(taskID)).
		Order(ent.Asc(comment.FieldCreatedAt)).All(ctx)
}

// ---- Notifications ----
func (r *Repo) ListNotifications(ctx context.Context, tenantID, userID int, unread bool) ([]*ent.Notification, error) {
	q := r.C.Notification.Query().Where(notification.TenantIDEQ(tenantID), notification.UserIDEQ(userID))
	if unread {
		q = q.Where(notification.IsReadEQ(false))
	}
	return q.Order(ent.Desc(notification.FieldCreatedAt)).Limit(50).All(ctx)
}

// ---- Project members ----
func (r *Repo) ListProjectMembers(ctx context.Context, tenantID, projectID int) ([]*ent.ProjectMember, error) {
	return r.C.ProjectMember.Query().Where(projectmember.TenantIDEQ(tenantID), projectmember.ProjectIDEQ(projectID)).All(ctx)
}

// ---- Audit ----
func (r *Repo) ListAuditLogs(ctx context.Context, tenantID, page, size int) ([]*ent.AuditLog, int, error) {
	q := r.C.AuditLog.Query().Where(auditlog.TenantIDEQ(tenantID))
	total, _ := q.Count(ctx)
	items, err := q.Offset((page - 1) * size).Limit(size).Order(ent.Desc(auditlog.FieldCreatedAt)).All(ctx)
	return items, total, err
}

// helpers
func NullableTime(s *string) *time.Time {
	if s == nil || *s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return nil
	}
	return &t
}
