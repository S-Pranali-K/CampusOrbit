package routes

import (
	"campus-orbit/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api")

	// 🔐 Auth
	api.POST("/register", handlers.Register)
	api.POST("/login", handlers.Login)
	api.POST("/update-password", handlers.UpdatePassword)

	// 📅 Events workflow
	api.POST("/events", handlers.CreateEvent)
	api.PUT("/events/:id", handlers.UpdateEvent)
	api.GET("/events", handlers.ListEvents)

	// 🟡 HOD ROUTES ✅
	api.GET("/events/hod-pending", handlers.ListHODPendingEvents)
	api.PUT("/events/hod-decide/:id", handlers.HODDecideEvent)

	// 🟢 PRINCIPAL ROUTES ✅
	api.GET("/events/pending", handlers.ListPendingEvents)
	api.GET("/events/approved", handlers.ListApprovedEvents)

	// ✅ Conflict check
	api.GET("/events/approved-by-date", handlers.GetApprovedByDate)

	// ✅ Final decision (Principal)
	api.PUT("/events/decide/:id", handlers.DecideEvent)

	// 📊 Reports
	api.POST("/reports", handlers.CreateReport)
	api.GET("/reports", handlers.ListReports)
	api.POST("/send-report", handlers.SendReport)

	// PDF download
	api.GET("/events/semester-pdf", handlers.DownloadSemesterEventsPDF)
	api.GET("/events/yearly-pdf", handlers.DownloadYearlyEventsPDF)

	api.POST("/admin/login", handlers.AdminLogin)
	api.GET("/admin/dashboard", handlers.GetAdminDashboard)
}
