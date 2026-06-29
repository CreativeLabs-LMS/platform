package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/maths-lms/backend/internal/adaptive"
	"github.com/maths-lms/backend/internal/auth"
	"github.com/maths-lms/backend/internal/config"
	"github.com/maths-lms/backend/internal/database"
	"github.com/maths-lms/backend/internal/handlers"
	"github.com/maths-lms/backend/internal/middleware"
	"github.com/maths-lms/backend/internal/models"
	redispkg "github.com/maths-lms/backend/internal/redis"
)

func main() {
	cfg := config.Load()
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx := context.Background()
	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database connection failed", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	rdb, err := redispkg.Connect(ctx, cfg.RedisURL)
	if err != nil {
		slog.Error("redis connection failed", "error", err)
		os.Exit(1)
	}
	defer rdb.Close()

	authSvc := auth.NewService(db, cfg.JWTSecret, cfg.PupilJWTExp, cfg.StaffJWTExp)
	adaptiveSvc := adaptive.NewService(db, rdb)
	h := &handlers.Handler{DB: db, Auth: authSvc, Adaptive: adaptiveSvc}

	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(middleware.CORS(cfg.CORSOrigin))
	r.Use(middleware.RateLimit(100, time.Minute))

	r.GET("/healthz", h.Healthz)
	r.GET("/readyz", h.Readyz)
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := r.Group("/api/v1")
	{
		api.POST("/auth/pupil-login", h.PupilLogin)
		api.POST("/auth/staff-login", h.StaffLogin)
		api.GET("/schools", h.ListSchools)
		api.POST("/auth/refresh", h.Refresh)
		api.DELETE("/auth/logout", h.Logout)

		api.POST("/platform/auth/login", h.PlatformLogin)
		api.GET("/platform/health", h.PlatformHealth)
		platform := api.Group("")
		platform.Use(middleware.PlatformAuth(h.Auth))
		{
			platform.GET("/platform/schools", h.PlatformListSchools)
			platform.POST("/platform/schools", h.PlatformCreateSchool)
			platform.GET("/platform/schools/:id/admins", h.PlatformListSchoolAdmins)
			platform.POST("/platform/schools/:id/admins", h.PlatformCreateSchoolAdmin)
		}

		authed := api.Group("")
		authed.Use(middleware.Auth(authSvc))
		{
			authed.GET("/auth/me", h.GetMe)

			authed.GET("/session/queue", middleware.RequireRoles(models.RolePupil), h.GetQueue)
			authed.POST("/session/answer", middleware.RequireRoles(models.RolePupil), h.SubmitAnswer)
			authed.POST("/session/mtc/complete", middleware.RequireRoles(models.RolePupil), h.CompleteMTC)
			authed.GET("/session/history", h.SessionHistory)
			authed.GET("/progress/mtc", middleware.RequireRoles(models.RolePupil), h.GetMTCProgress)

			authed.GET("/curriculum/modules", h.ListModules)
			authed.GET("/curriculum/modules/:id", h.GetModule)
			authed.GET("/curriculum/questions/:id", h.GetQuestion)

			authed.GET("/progress/skills", h.GetSkills)
			authed.GET("/progress/badges", h.GetBadges)

			authed.GET("/assessments", h.ListAssessments)
			authed.POST("/assessments/:id/start", middleware.RequireRoles(models.RolePupil), h.StartAssessment)

			teacher := authed.Group("")
			teacher.Use(middleware.RequireRoles(models.RoleTeacher, models.RoleSENCO, models.RoleHead))
			{
				teacher.GET("/teacher/pupils", h.ListClassPupils)
				teacher.GET("/teacher/markings/pending", h.ListPendingMarkings)
				teacher.POST("/teacher/markings/:id", h.SubmitMarking)
				teacher.GET("/teacher/class", h.ClassOverview)
				teacher.GET("/teacher/school", h.SchoolOverview)
				teacher.GET("/teacher/pupil/:id", h.PupilDetail)
				teacher.GET("/teacher/pupil/:id/mtc", h.GetPupilMTCAssessment)
				teacher.GET("/teacher/alerts", h.TeacherAlerts)
				teacher.POST("/teacher/assign", h.TeacherAssign)
				teacher.GET("/teacher/intervention-groups", h.ListInterventionGroups)
				teacher.POST("/teacher/intervention-groups", h.CreateInterventionGroup)
			}

			senco := authed.Group("")
			senco.Use(middleware.RequireRoles(models.RoleSENCO, models.RoleHead, models.RoleITAdmin))
			{
				senco.PATCH("/senco/pupil/:id/send-flags", h.UpdateSendFlags)
			}

			admin := authed.Group("")
			admin.Use(middleware.RequireRoles(models.RoleITAdmin, models.RoleHead))
			{
				admin.GET("/admin/classrooms", h.ListClassrooms)
				admin.POST("/admin/classrooms", h.CreateClassroom)
				admin.PATCH("/admin/classrooms/:id", h.UpdateClassroom)
				admin.DELETE("/admin/classrooms/:id", h.DeleteClassroom)
				admin.GET("/admin/users", h.ListAdminUsers)
				admin.POST("/admin/users", h.CreateUser)
				admin.PATCH("/admin/users/:id", h.UpdateUser)
				admin.POST("/admin/users/bulk", h.BulkImportUsers)
				admin.POST("/admin/users/bulk-csv", h.BulkImportCSV)
				admin.DELETE("/admin/users/:id", h.DeleteUser)
				admin.GET("/admin/export", h.ExportData)
			}
		}
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("server starting", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	slog.Info("server stopped")
}
