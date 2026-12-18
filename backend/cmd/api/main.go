package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/aurex/projectsphere/internal/config"
	"github.com/aurex/projectsphere/internal/db"
	"github.com/aurex/projectsphere/internal/handler"
	"github.com/aurex/projectsphere/internal/middleware"
	"github.com/aurex/projectsphere/internal/repository"
	"github.com/aurex/projectsphere/internal/service"
	_ "github.com/aurex/projectsphere/docs"
)

// @title ProjectSphere API
// @version 1.0
// @host localhost:8080
// @BasePath /api
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg := config.Load()
	client, err := db.Connect(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	if len(os.Args) > 1 && os.Args[1] == "seed" {
		if err := seedAll(context.Background(), client); err != nil {
			log.Fatalf("seed: %v", err)
		}
		return
	}

	repo := repository.New(client)
	svc := service.New(repo)
	h := &handler.Handler{Cfg: cfg, R: repo, S: svc}

	r := gin.New()
	r.Use(middleware.Logger(), middleware.Recovery())
	r.Use(cors.New(cors.Config{
		AllowAllOrigins: true,
		AllowHeaders:    []string{"Origin", "Content-Type", "Authorization"},
		AllowMethods:    []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
	}))

	api := r.Group("/api")
	api.GET("/health", h.Health)
	api.POST("/auth/login", h.Login)

	authed := api.Group("")
	authed.Use(middleware.Auth(cfg.JWTSecret))
	{
		authed.GET("/auth/me", h.Me)

		admin := authed.Group("/admin")
		admin.Use(middleware.RequireRole("super_admin"))
		{
			admin.GET("/tenants", h.ListTenants)
			admin.POST("/tenants", h.CreateTenant)
			admin.PATCH("/tenants/:id/status", h.UpdateTenantStatus)
			admin.GET("/dashboard", h.AdminDashboard)
		}

		tenant := authed.Group("")
		tenant.Use(middleware.RequireRole("org_admin", "project_manager", "team_member"))
		{
			tenant.GET("/dashboard", h.Dashboard)

			tenant.GET("/org", h.GetOrg)
			tenant.PATCH("/org", middleware.RequireRole("org_admin"), h.UpdateOrg)

			tenant.GET("/users", h.ListUsers)
			tenant.POST("/users", middleware.RequireRole("org_admin"), h.CreateUser)
			tenant.PATCH("/users/:id", middleware.RequireRole("org_admin"), h.UpdateUser)

			tenant.GET("/projects", h.ListProjects)
			tenant.POST("/projects", middleware.RequireRole("org_admin", "project_manager"), h.CreateProject)
			tenant.GET("/projects/:id", h.GetProject)
			tenant.PATCH("/projects/:id", middleware.RequireRole("org_admin", "project_manager"), h.UpdateProject)
			tenant.DELETE("/projects/:id", middleware.RequireRole("org_admin"), h.DeleteProject)
			tenant.GET("/projects/:id/members", h.ListProjectMembers)
			tenant.POST("/projects/:id/members", middleware.RequireRole("org_admin", "project_manager"), h.AddProjectMembers)

			tenant.GET("/tasks", h.ListTasks)
			tenant.POST("/tasks", middleware.RequireRole("org_admin", "project_manager"), h.CreateTask)
			tenant.GET("/tasks/:id", h.GetTask)
			tenant.PATCH("/tasks/:id", h.UpdateTask)
			tenant.DELETE("/tasks/:id", middleware.RequireRole("org_admin", "project_manager"), h.DeleteTask)

			tenant.GET("/tasks/:id/comments", h.ListComments)
			tenant.POST("/tasks/:id/comments", h.CreateComment)

			tenant.GET("/tasks/:id/attachments", h.ListAttachments)
			tenant.POST("/tasks/:id/attachments", h.UploadAttachment)
			tenant.GET("/attachments/:id/download", h.DownloadAttachment)

			tenant.GET("/notifications", h.ListNotifications)
			tenant.PATCH("/notifications/:id/read", h.MarkNotificationRead)

			tenant.GET("/audit-logs", middleware.RequireRole("org_admin", "project_manager"), h.ListAuditLogs)
		}
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
