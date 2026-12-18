package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/aurex/projectsphere/internal/config"
	"github.com/aurex/projectsphere/internal/db"
	"github.com/aurex/projectsphere/internal/ent"
	"github.com/aurex/projectsphere/internal/ent/user"
	"github.com/aurex/projectsphere/internal/handler"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/internal/repository"
	"github.com/aurex/projectsphere/internal/service"
	"github.com/aurex/projectsphere/pkg/jwt"
)

func setup(t *testing.T) (*gin.Engine, *ent.Client, *config.Config) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	_ = godotenv.Load("../../.env")
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL not set")
	}
	cfg := config.Load()
	c, err := db.Connect(cfg)
	if err != nil {
		t.Fatalf("db: %v", err)
	}
	t.Cleanup(func() { c.Close() })
	ctx := context.Background()
	_, _ = c.Comment.Delete().Exec(ctx)
	_, _ = c.Attachment.Delete().Exec(ctx)
	_, _ = c.Notification.Delete().Exec(ctx)
	_, _ = c.AuditLog.Delete().Exec(ctx)
	_, _ = c.ProjectMember.Delete().Exec(ctx)
	_, _ = c.Task.Delete().Exec(ctx)
	_, _ = c.Project.Delete().Exec(ctx)
	_, _ = c.User.Delete().Exec(ctx)
	_, _ = c.Tenant.Delete().Exec(ctx)

	repo := repository.New(c)
	svc := service.New(repo)
	h := &handler.Handler{Cfg: cfg, R: repo, S: svc}

	r := gin.New()
	api := r.Group("/api")
	api.POST("/auth/login", h.Login)
	api.GET("/health", h.Health)
	a := api.Group("")
	a.Use(middleware.Auth(cfg.JWTSecret))
	{
		a.GET("/auth/me", h.Me)
		admin := a.Group("/admin")
		admin.Use(middleware.RequireRole("super_admin"))
		{
			admin.GET("/tenants", h.ListTenants)
			admin.POST("/tenants", h.CreateTenant)
		}
		tenant := a.Group("")
		tenant.Use(middleware.RequireRole("org_admin", "project_manager", "team_member"))
		{
			tenant.GET("/projects", h.ListProjects)
			tenant.POST("/projects", middleware.RequireRole("org_admin", "project_manager"), h.CreateProject)
			tenant.GET("/projects/:id", h.GetProject)
			tenant.GET("/tasks", h.ListTasks)
			tenant.POST("/tasks", middleware.RequireRole("org_admin", "project_manager"), h.CreateTask)
			tenant.PATCH("/tasks/:id", h.UpdateTask)
			tenant.GET("/dashboard", h.Dashboard)
		}
	}
	return r, c, cfg
}

func doReq(r *gin.Engine, method, path, token string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func login(t *testing.T, r *gin.Engine, email string) string {
	t.Helper()
	w := doReq(r, "POST", "/api/auth/login", "", map[string]string{"email": email, "password": "Password123!"})
	if w.Code != 200 {
		t.Fatalf("login %s: %d %s", email, w.Code, w.Body.String())
	}
	var body struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return body.Data.Token
}

func seedBasics(t *testing.T, c *ent.Client) (acmeID, globexID int) {
	t.Helper()
	ctx := context.Background()
	hash, _ := jwt.HashPassword("Password123!")
	acme, _ := c.Tenant.Create().SetName("Acme").SetSlug("acme").SetContactEmail("a@acme.test").Save(ctx)
	globex, _ := c.Tenant.Create().SetName("Globex").SetSlug("globex").SetContactEmail("a@globex.test").Save(ctx)
	_, _ = c.User.Create().SetTenantID(acme.ID).SetEmail("admin@acme.test").SetPasswordHash(hash).SetFullName("A Admin").SetRole(user.RoleOrgAdmin).Save(ctx)
	_, _ = c.User.Create().SetTenantID(acme.ID).SetEmail("pm@acme.test").SetPasswordHash(hash).SetFullName("A PM").SetRole(user.RoleProjectManager).Save(ctx)
	_, _ = c.User.Create().SetTenantID(acme.ID).SetEmail("dev@acme.test").SetPasswordHash(hash).SetFullName("A Dev").SetRole(user.RoleTeamMember).Save(ctx)
	_, _ = c.User.Create().SetTenantID(globex.ID).SetEmail("admin@globex.test").SetPasswordHash(hash).SetFullName("G Admin").SetRole(user.RoleOrgAdmin).Save(ctx)
	_, _ = c.User.Create().SetEmail("super@aurex.test").SetPasswordHash(hash).SetFullName("Super").SetRole(user.RoleSuperAdmin).Save(ctx)
	return acme.ID, globex.ID
}

func TestLogin_WrongPassword_401(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	w := doReq(r, "POST", "/api/auth/login", "", map[string]string{"email": "admin@acme.test", "password": "wrong"})
	if w.Code != 401 {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestMe_NoToken_401(t *testing.T) {
	r, _, _ := setup(t)
	w := doReq(r, "GET", "/api/auth/me", "", nil)
	if w.Code != 401 {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}

func TestRBAC_TeamMemberCannotCreateProject_403(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	tok := login(t, r, "dev@acme.test")
	w := doReq(r, "POST", "/api/projects", tok, map[string]any{"name": "Hack"})
	if w.Code != 403 {
		t.Fatalf("expected 403, got %d %s", w.Code, w.Body.String())
	}
}

func TestSuperAdmin_CannotHitTenantRoutes_403(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	tok := login(t, r, "super@aurex.test")
	w := doReq(r, "GET", "/api/projects", tok, nil)
	if w.Code != 403 {
		t.Fatalf("expected 403, got %d", w.Code)
	}
}

func TestTenantIsolation_ProjectListScoped(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	tokA := login(t, r, "admin@acme.test")
	w := doReq(r, "POST", "/api/projects", tokA, map[string]any{"name": "AcmeProj"})
	if w.Code != 201 {
		t.Fatalf("create project: %d %s", w.Code, w.Body.String())
	}
	tokG := login(t, r, "admin@globex.test")
	w = doReq(r, "GET", "/api/projects", tokG, nil)
	var body struct {
		Data struct {
			Total int `json:"total"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	if body.Data.Total != 0 {
		t.Fatalf("tenant isolation broken: Globex sees %d projects", body.Data.Total)
	}
}

func TestTenantIsolation_CrossTenantTask404(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	tokA := login(t, r, "admin@acme.test")
	w := doReq(r, "POST", "/api/projects", tokA, map[string]any{"name": "P"})
	var pBody struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &pBody)
	w = doReq(r, "POST", "/api/tasks", tokA, map[string]any{"project_id": pBody.Data.ID, "title": "T1"})
	if w.Code != 201 {
		t.Fatalf("create task: %d %s", w.Code, w.Body.String())
	}
	var tBody struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &tBody)

	tokG := login(t, r, "admin@globex.test")
	w = doReq(r, "PATCH", "/api/tasks/"+itoa(tBody.Data.ID), tokG, map[string]any{"status": "done"})
	if w.Code != 404 {
		t.Fatalf("expected 404 for cross-tenant task update, got %d", w.Code)
	}
}

func TestProjectCRUD_HappyPath(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	tok := login(t, r, "admin@acme.test")
	w := doReq(r, "POST", "/api/projects", tok, map[string]any{"name": "Crud", "priority": "high"})
	if w.Code != 201 {
		t.Fatalf("create: %d", w.Code)
	}
	w = doReq(r, "GET", "/api/projects", tok, nil)
	if w.Code != 200 {
		t.Fatalf("list: %d", w.Code)
	}
}

func TestTask_CreateInTransaction_NotificationCreated(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	tok := login(t, r, "pm@acme.test")
	w := doReq(r, "POST", "/api/projects", tok, map[string]any{"name": "TProj"})
	var pBody struct {
		Data struct {
			ID int `json:"id"`
		} `json:"data"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &pBody)

	// find dev user id
	ctx := context.Background()
	dev, _ := c.User.Query().Where(user.EmailEQ("dev@acme.test")).Only(ctx)
	w = doReq(r, "POST", "/api/tasks", tok, map[string]any{"project_id": pBody.Data.ID, "title": "Work", "assignee_id": dev.ID})
	if w.Code != 201 {
		t.Fatalf("create task: %d %s", w.Code, w.Body.String())
	}
	n, _ := c.Notification.Query().Count(ctx)
	if n != 1 {
		t.Fatalf("expected 1 notification from tx, got %d", n)
	}
}

func TestDashboard_Counts(t *testing.T) {
	r, c, _ := setup(t)
	seedBasics(t, c)
	tok := login(t, r, "admin@acme.test")
	w := doReq(r, "GET", "/api/dashboard", tok, nil)
	if w.Code != 200 {
		t.Fatalf("dashboard: %d %s", w.Code, w.Body.String())
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
