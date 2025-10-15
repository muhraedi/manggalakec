package http

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, h *Handler, jwtSecret string) {
	api := app.Group("/api")

	// public
	api.Get("/profile", h.GetProfile)
	api.Get("/activities", h.ListActivities)
	api.Get("/documents", h.ListDocuments)
	api.Get("/activity/:id/photos", h.ListActivityPhotos)

	// auth
	api.Post("/login", h.Login)
	api.Post("/seed-admin", h.SeedAdmin) // pakai sekali untuk bikin admin awal

	// admin with middleware
	app.Use(AdminAuth(jwtSecret))
	api.Post("/admin/profile", h.UpsertProfile)
	api.Post("/admin/activities", h.CreateActivity)
	api.Put("/admin/activities/:id", h.UpdateActivity)
	api.Delete("/admin/activities/:id", h.DeleteActivity)
	api.Post("/admin/documents/upload", h.UploadDocument)
	api.Post("/admin/activities/:id/photos", h.UploadActivityPhotos)
}
