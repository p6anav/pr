package handler

import (
	"time"

	"github.com/gin-gonic/gin"

	"github.com/aurex/projectsphere/internal/ent"
	"github.com/aurex/projectsphere/internal/ent/project"
	"github.com/aurex/projectsphere/internal/ent/task"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/pkg/response"
)

// @Summary Tenant dashboard stats
// @Tags dashboard
// @Security BearerAuth
// @Router /dashboard [get]
func (h *Handler) Dashboard(c *gin.Context) {
	tid := c.GetInt(middleware.CtxTenantID)
	ctx := c.Request.Context()
	projectsTotal, _ := h.R.C.Project.Query().Where(project.TenantIDEQ(tid)).Count(ctx)
	projectsActive, _ := h.R.C.Project.Query().Where(project.TenantIDEQ(tid), project.StatusEQ(project.StatusActive)).Count(ctx)
	tasksTotal, _ := h.R.C.Task.Query().Where(task.TenantIDEQ(tid)).Count(ctx)
	tasksTodo, _ := h.R.C.Task.Query().Where(task.TenantIDEQ(tid), task.StatusEQ(task.StatusTodo)).Count(ctx)
	tasksInProg, _ := h.R.C.Task.Query().Where(task.TenantIDEQ(tid), task.StatusEQ(task.StatusInProgress)).Count(ctx)
	tasksDone, _ := h.R.C.Task.Query().Where(task.TenantIDEQ(tid), task.StatusEQ(task.StatusDone)).Count(ctx)
	overdue, _ := h.R.C.Task.Query().Where(task.TenantIDEQ(tid), task.StatusNEQ(task.StatusDone), task.DueDateLT(time.Now())).Count(ctx)
	recent, _ := h.R.C.Task.Query().Where(task.TenantIDEQ(tid)).Order(ent.Desc(task.FieldCreatedAt)).Limit(10).All(ctx)
	response.OK(c, gin.H{
		"projects_total": projectsTotal, "projects_active": projectsActive,
		"tasks_total": tasksTotal, "tasks_todo": tasksTodo, "tasks_in_progress": tasksInProg, "tasks_done": tasksDone,
		"tasks_overdue": overdue, "recent_tasks": recent,
	})
}
