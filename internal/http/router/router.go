package router

import (
	"fmt"

	"cbt_apep/internal/assignments"
	"cbt_apep/internal/audit"
	"cbt_apep/internal/auth"
	"cbt_apep/internal/config"
	"cbt_apep/internal/db"
	"cbt_apep/internal/exambanks"
	"cbt_apep/internal/exams"
	"cbt_apep/internal/http/handler"
	appmiddleware "cbt_apep/internal/http/middleware"
	"cbt_apep/internal/logger"
	"cbt_apep/internal/materials"
	"cbt_apep/internal/masterdata"
	"cbt_apep/internal/results"
	"cbt_apep/internal/runtimeexam"
	"cbt_apep/internal/students"
	"cbt_apep/internal/users"

	"github.com/labstack/echo/v4"
	middlewareEcho "github.com/labstack/echo/v4/middleware"
)

func New(cfg *config.Config, log *logger.Logger, database *db.Client) *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true
	e.Server.ReadTimeout = cfg.HTTP.ReadTimeout
	e.Server.WriteTimeout = cfg.HTTP.WriteTimeout

	e.Use(appmiddleware.RequestID())
	e.Use(appmiddleware.SecurityHeaders())
	e.Use(appmiddleware.Recover(log))
	e.Use(appmiddleware.RequestLogger(log))
	e.Use(middlewareEcho.BodyLimit(bodyLimit(cfg.Limits.RequestBodyBytes)))
	e.Use(middlewareEcho.TimeoutWithConfig(middlewareEcho.TimeoutConfig{
		Timeout: cfg.HTTP.RequestTimeout,
	}))
	e.Use(middlewareEcho.CORS())
	e.Use(appmiddleware.CSRF(&cfg.CSRF))

	// ── Static file server: serve folder web/ ────────────────────────────────
	// Akses: http://localhost:8080/backpanel/dashboard.html
	//        http://localhost:8080/student/auth/login.html
	e.Static("/", "web")

	auditRepository := audit.NewRepository(database)
	auditService := audit.NewService(auditRepository)
	authRepository := auth.NewUserRepository(database)
	authService := auth.NewService(cfg, authRepository, auditService)
	examBankRepository := exambanks.NewRepository(database)
	examBankService := exambanks.NewService(examBankRepository, auditService)
	examsRepository := exams.NewRepository(database)
	examsService := exams.NewService(examsRepository, auditService)
	runtimeRepository := runtimeexam.NewRepository(database)
	runtimeService := runtimeexam.NewService(runtimeRepository, auditService)
	resultsRepository := results.NewRepository(database)
	resultsService := results.NewService(resultsRepository, auditService)
	materialsRepository := materials.NewRepository(database)
	materialsService := materials.NewService(materialsRepository, auditService)
	assignmentsRepository := assignments.NewRepository(database)
	assignmentsService := assignments.NewService(assignmentsRepository, auditService)
	masterDataRepository := masterdata.NewRepository(database)
	masterDataService := masterdata.NewService(masterDataRepository, auditService)
	studentsRepository := students.NewRepository(database)
	studentsService := students.NewService(studentsRepository, auditService)
	usersRepository := users.NewRepository(database)
	usersService := users.NewService(usersRepository, auditService)
	healthHandler := handler.NewHealthHandler(cfg, database)
	authHandler := handler.NewAuthHandler(authService)
	adminHandler := handler.NewAdminHandler()
	auditHandler := handler.NewAuditHandler(auditService)
	uploadHandler := handler.NewUploadHandler(cfg)
	examBankHandler := handler.NewExamBankHandler(examBankService)
	examsHandler := handler.NewExamsHandler(examsService)
	runtimeHandler := handler.NewRuntimeExamHandler(runtimeService)
	resultsHandler := handler.NewResultsHandler(resultsService)
	materialsHandler := handler.NewMaterialsHandler(materialsService)
	assignmentsHandler := handler.NewAssignmentsHandler(assignmentsService)
	masterDataHandler := handler.NewMasterDataHandler(masterDataService)
	studentsHandler := handler.NewStudentsHandler(studentsService)
	usersHandler := handler.NewUsersHandler(usersService)

	api := e.Group("/api/v1")
	api.GET("/health", healthHandler.GetHealth)
	api.GET("/csrf-token", authHandler.CSRFToken)
	api.POST("/auth/login", authHandler.Login, appmiddleware.LoginRateLimit(&cfg.RateLimit, log))
	api.POST("/auth/refresh", authHandler.Refresh)

	authenticated := api.Group("")
	authenticated.Use(appmiddleware.Auth(authService))
	authenticated.GET("/auth/me", authHandler.Me)
	authenticated.POST("/auth/logout", authHandler.Logout)
	authenticated.GET("/me/exams/active", runtimeHandler.ListActive)
	authenticated.POST("/me/exams/:examId/start", runtimeHandler.Start)
	authenticated.GET("/me/exams/:examId/questions", runtimeHandler.ListQuestions)
	authenticated.GET("/me/exams/:examId/questions/:questionId", runtimeHandler.GetQuestion)
	authenticated.PUT("/me/exams/:examId/questions/:questionId/answer", runtimeHandler.SaveAnswer)
	authenticated.PUT("/me/exams/:examId/questions/:questionId/doubtful", runtimeHandler.MarkDoubtful)
	authenticated.GET("/me/exams/:examId/result", resultsHandler.MyResult)
	authenticated.GET("/me/exams/:examId/recovery", runtimeHandler.Recovery)
	authenticated.POST("/me/exams/:examId/sync", runtimeHandler.Sync)
	authenticated.POST("/me/exams/:examId/submit", runtimeHandler.Submit)
	authenticated.GET("/me/materials", materialsHandler.StudentList)
	authenticated.GET("/me/materials/:id", materialsHandler.StudentGet)
	authenticated.POST("/me/assignments/:id/submissions", assignmentsHandler.Submit)

	admin := authenticated.Group("/admin")
	admin.Use(appmiddleware.RequireRoles("admin"))
	admin.GET("/dashboard", adminHandler.GetDashboard)
	admin.GET("/audit-logs", auditHandler.List)
	admin.POST("/upload", uploadHandler.Upload)
	admin.GET("/exams", examsHandler.List)
	admin.POST("/exams", examsHandler.Create)
	admin.GET("/exams/:id", examsHandler.Get)
	admin.PUT("/exams/:id", examsHandler.Update)
	admin.DELETE("/exams/:id", examsHandler.Delete)
	admin.POST("/exams/:id/activate", examsHandler.Activate)
	admin.POST("/exams/:id/deactivate", examsHandler.Deactivate)
	admin.POST("/exams/:id/token/refresh", examsHandler.RefreshToken)
	admin.GET("/exams/:examId/participants/status", runtimeHandler.ParticipantStatuses)
	admin.POST("/exams/:id/score/:studentId", resultsHandler.ScoreExam)
	admin.GET("/exams/:id/results", resultsHandler.ListExamResults)
	admin.PUT("/exams/:id/students/:studentId/essay-grade", resultsHandler.GradeEssay)
	admin.GET("/materials", materialsHandler.List)
	admin.POST("/materials", materialsHandler.Create)
	admin.GET("/materials/:id", materialsHandler.Get)
	admin.PUT("/materials/:id", materialsHandler.Update)
	admin.DELETE("/materials/:id", materialsHandler.Delete)
	admin.GET("/assignments", assignmentsHandler.List)
	admin.POST("/assignments", assignmentsHandler.Create)
	admin.GET("/assignments/:id", assignmentsHandler.Get)
	admin.PUT("/assignments/:id", assignmentsHandler.Update)
	admin.DELETE("/assignments/:id", assignmentsHandler.Delete)
	admin.GET("/assignments/:id/submissions", assignmentsHandler.ListSubmissions)
	admin.PUT("/submissions/:id/grade", assignmentsHandler.GradeSubmission)
	admin.GET("/exam-banks", examBankHandler.ListExamBanks)
	admin.POST("/exam-banks", examBankHandler.CreateExamBank)
	admin.GET("/exam-banks/:id", examBankHandler.GetExamBank)
	admin.PUT("/exam-banks/:id", examBankHandler.UpdateExamBank)
	admin.DELETE("/exam-banks/:id", examBankHandler.DeleteExamBank)
	admin.GET("/exam-banks/:id/questions", examBankHandler.ListQuestions)
	admin.POST("/exam-banks/:id/questions", examBankHandler.CreateQuestion)
	admin.GET("/questions/:id", examBankHandler.GetQuestion)
	admin.PUT("/questions/:id", examBankHandler.UpdateQuestion)
	admin.DELETE("/questions/:id", examBankHandler.DeleteQuestion)
	admin.GET("/users", usersHandler.List)
	admin.POST("/users", usersHandler.Create)
	admin.GET("/users/:id", usersHandler.Get)
	admin.PUT("/users/:id", usersHandler.Update)
	admin.DELETE("/users/:id", usersHandler.Delete)
	admin.GET("/students", studentsHandler.List)
	admin.POST("/students", studentsHandler.Create)
	admin.GET("/students/:id", studentsHandler.Get)
	admin.PUT("/students/:id", studentsHandler.Update)
	admin.DELETE("/students/:id", studentsHandler.Delete)
	admin.GET("/classes", masterDataHandler.List("classes"))
	admin.POST("/classes", masterDataHandler.Create("classes"))
	admin.GET("/classes/:id", masterDataHandler.Get("classes"))
	admin.PUT("/classes/:id", masterDataHandler.Update("classes"))
	admin.DELETE("/classes/:id", masterDataHandler.Delete("classes"))
	admin.GET("/levels", masterDataHandler.List("levels"))
	admin.POST("/levels", masterDataHandler.Create("levels"))
	admin.GET("/levels/:id", masterDataHandler.Get("levels"))
	admin.PUT("/levels/:id", masterDataHandler.Update("levels"))
	admin.DELETE("/levels/:id", masterDataHandler.Delete("levels"))
	admin.GET("/departments", masterDataHandler.List("departments"))
	admin.POST("/departments", masterDataHandler.Create("departments"))
	admin.GET("/departments/:id", masterDataHandler.Get("departments"))
	admin.PUT("/departments/:id", masterDataHandler.Update("departments"))
	admin.DELETE("/departments/:id", masterDataHandler.Delete("departments"))
	admin.GET("/subjects", masterDataHandler.List("subjects"))
	admin.POST("/subjects", masterDataHandler.Create("subjects"))
	admin.GET("/subjects/:id", masterDataHandler.Get("subjects"))
	admin.PUT("/subjects/:id", masterDataHandler.Update("subjects"))
	admin.DELETE("/subjects/:id", masterDataHandler.Delete("subjects"))
	admin.GET("/exam-types", masterDataHandler.List("exam_types"))
	admin.POST("/exam-types", masterDataHandler.Create("exam_types"))
	admin.GET("/exam-types/:id", masterDataHandler.Get("exam_types"))
	admin.PUT("/exam-types/:id", masterDataHandler.Update("exam_types"))
	admin.DELETE("/exam-types/:id", masterDataHandler.Delete("exam_types"))
	admin.GET("/sessions", masterDataHandler.List("exam_sessions"))
	admin.POST("/sessions", masterDataHandler.Create("exam_sessions"))
	admin.GET("/sessions/:id", masterDataHandler.Get("exam_sessions"))
	admin.PUT("/sessions/:id", masterDataHandler.Update("exam_sessions"))
	admin.DELETE("/sessions/:id", masterDataHandler.Delete("exam_sessions"))

	return e
}

func bodyLimit(bytes int64) string {
	if bytes <= 0 {
		return "2M"
	}
	return fmt.Sprintf("%d", bytes)
}
