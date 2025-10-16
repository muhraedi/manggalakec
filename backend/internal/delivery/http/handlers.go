package http

import (
	"fmt"
	"strconv"
	"time"

	"manggalakec/internal/entity"
	"manggalakec/internal/usecase"
	"manggalakec/pkg/auth"
	"manggalakec/pkg/storage"

	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

type Handler struct {
	uc        *usecase.Usecase
	store     *storage.MinioStore
	jwtSecret string
	maxUpload int64
}

func NewHandler(uc *usecase.Usecase, store *storage.MinioStore, jwtSecret string, maxUploadMB int64) *Handler {
	return &Handler{uc: uc, store: store, jwtSecret: jwtSecret, maxUpload: maxUploadMB * 1024 * 1024}
}

// Public
func (h *Handler) GetProfile(c *fiber.Ctx) error {
	p, err := h.uc.GetProfile()
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "profile not found"})
	}
	return c.JSON(p)
}
func (h *Handler) ListActivities(c *fiber.Ctx) error {
	a, err := h.uc.ListActivities()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(a)
}
func (h *Handler) ListDocuments(c *fiber.Ctx) error {
	d, err := h.uc.ListDocuments()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(d)
}
func (h *Handler) ListActivityPhotos(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid activity id"})
	}

	photos, err := h.uc.ListActivityPhotos(uint(id))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(photos)
}

// Auth
func (h *Handler) SeedAdmin(c *fiber.Ctx) error {
	// sekali pakai untuk buat admin awal
	var body struct{ Username, Password string }
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "bad request"})
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	u := &entity.User{Username: body.Username, Password: string(hash), Role: "admin"}
	if err := h.uc.CreateUser(u); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (h *Handler) Login(c *fiber.Ctx) error {
	var body struct{ Username, Password string }
	if err := c.BodyParser(&body); err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "bad request"})
	}
	u, err := h.uc.GetUserByUsername(body.Username)
	if err != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}
	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(body.Password)) != nil {
		return c.Status(401).JSON(fiber.Map{"error": "invalid credentials"})
	}
	token, _ := auth.CreateToken(h.jwtSecret, u.Username, u.Role, 24*time.Hour)
	return c.JSON(fiber.Map{"token": token})
}

// Admin
func (h *Handler) UpsertProfile(c *fiber.Ctx) error {
	// Ambil data lama (jika ada)
	existing, _ := h.uc.GetProfile()

	name := c.FormValue("name")
	address := c.FormValue("address")
	description := c.FormValue("description")
	phone := c.FormValue("phone")
	email := c.FormValue("email")

	var photoURL string
	fileHeader, err := c.FormFile("photo")
	if err == nil && fileHeader.Size > 0 {
		file, err := fileHeader.Open()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to open photo"})
		}
		defer file.Close()

		objectName := fmt.Sprintf("profile/%d-%s", time.Now().Unix(), sanitizeFilename(fileHeader.Filename))
		url, err := h.store.Upload(c.Context(), objectName, file, fileHeader.Size, fileHeader.Header.Get("Content-Type"))
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": "failed to upload photo"})
		}
		photoURL = url
	}

	// Isi ulang data lama jika ada
	p := &entity.Profile{
		ID:          existing.ID, // ← ini penting agar Save() melakukan update
		Name:        name,
		Address:     address,
		Description: description,
		Phone:       phone,
		Email:       email,
	}

	// Hanya ganti foto jika ada file baru
	if photoURL != "" {
		p.PhotoURL = photoURL
	} else {
		p.PhotoURL = existing.PhotoURL
	}

	if err := h.uc.UpsertProfile(p); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(p)
}

func (h *Handler) CreateActivity(c *fiber.Ctx) error {
	title := c.FormValue("title")
	content := c.FormValue("content")
	start := c.FormValue("start_date")
	end := c.FormValue("end_date")

	var startDate, endDate *time.Time
	if start != "" {
		t, _ := time.Parse("2006-01-02", start)
		startDate = &t
	}
	if end != "" {
		t, _ := time.Parse("2006-01-02", end)
		endDate = &t
	}

	var coverURL string
	fileHeader, err := c.FormFile("cover")
	if err == nil && fileHeader.Size > 0 {
		file, _ := fileHeader.Open()
		defer file.Close()
		objectName := fmt.Sprintf("covers/%d-%s", time.Now().Unix(), sanitizeFilename(fileHeader.Filename))
		url, _ := h.store.Upload(c.Context(), objectName, file, fileHeader.Size, fileHeader.Header.Get("Content-Type"))
		coverURL = url
	}

	a := entity.Activity{
		Title:     title,
		Content:   content,
		StartDate: startDate,
		EndDate:   endDate,
		CoverURL:  coverURL,
	}

	if err := h.uc.CreateActivity(&a); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(a)
}

func (h *Handler) UpdateActivity(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	a, err := h.uc.GetActivity(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "activity not found"})
	}

	title := c.FormValue("title")
	content := c.FormValue("content")
	start := c.FormValue("start_date")
	end := c.FormValue("end_date")

	if title != "" {
		a.Title = title
	}
	if content != "" {
		a.Content = content
	}
	if start != "" {
		t, _ := time.Parse("2006-01-02", start)
		a.StartDate = &t
	}
	if end != "" {
		t, _ := time.Parse("2006-01-02", end)
		a.EndDate = &t
	}

	fileHeader, err := c.FormFile("cover")
	if err == nil && fileHeader.Size > 0 {
		file, _ := fileHeader.Open()
		defer file.Close()
		objectName := fmt.Sprintf("covers/%d-%s", time.Now().Unix(), sanitizeFilename(fileHeader.Filename))
		url, _ := h.store.Upload(c.Context(), objectName, file, fileHeader.Size, fileHeader.Header.Get("Content-Type"))
		a.CoverURL = url
	}

	if err := h.uc.UpdateActivity(a); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(a)
}

func (h *Handler) DeleteActivity(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	if err := h.uc.DeleteActivity(uint(id)); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(fiber.Map{"deleted": id})
}

func (h *Handler) UploadActivityPhotos(c *fiber.Ctx) error {
	id, _ := strconv.Atoi(c.Params("id"))
	activity, err := h.uc.GetActivity(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "activity not found"})
	}

	form, err := c.MultipartForm()
	if err != nil || form.File["file"] == nil {
		return c.Status(400).JSON(fiber.Map{"error": "no files provided"})
	}

	captions := form.Value["caption"]
	var results []entity.ActivityPhoto

	for i, fileHeader := range form.File["file"] {
		file, _ := fileHeader.Open()
		defer file.Close()

		objectName := fmt.Sprintf("activity_photos/%d-%d-%s", activity.ID, time.Now().Unix(), sanitizeFilename(fileHeader.Filename))
		url, _ := h.store.Upload(c.Context(), objectName, file, fileHeader.Size, fileHeader.Header.Get("Content-Type"))

		caption := ""
		if i < len(captions) {
			caption = captions[i]
		}

		photo := entity.ActivityPhoto{
			ActivityID: activity.ID,
			FileURL:    url,
			Caption:    caption,
		}
		h.uc.CreateActivityPhoto(&photo)
		results = append(results, photo)
	}

	return c.JSON(results)
}

func (h *Handler) UploadDocument(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "file required"})
	}
	if fileHeader.Size > h.maxUpload {
		return c.Status(413).JSON(fiber.Map{"error": "file too large"})
	}
	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	defer file.Close()

	pn := sanitizeFilename(fileHeader.Filename)
	objectName := fmt.Sprintf("docs/%d-%s", time.Now().Unix(), pn)
	url, err := h.store.Upload(c.Context(), objectName, file, fileHeader.Size, fileHeader.Header.Get("Content-Type"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	doc := entity.Document{Title: fileHeader.Filename, FileURL: url, MimeType: fileHeader.Header.Get("Content-Type"), Size: fileHeader.Size}
	if err := h.uc.CreateDocument(&doc); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}
	return c.JSON(doc)
}

func (h *Handler) UpdateDocument(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(400).JSON(fiber.Map{"error": "invalid document id"})
	}

	doc, err := h.uc.GetDocument(uint(id))
	if err != nil {
		return c.Status(404).JSON(fiber.Map{"error": "document not found"})
	}

	fileHeader, err := c.FormFile("file")
	if err != nil || fileHeader.Size == 0 {
		return c.Status(400).JSON(fiber.Map{"error": "file required"})
	}

	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to open file"})
	}
	defer file.Close()

	objectName := fmt.Sprintf("documents/%d-%s", time.Now().Unix(), sanitizeFilename(fileHeader.Filename))
	url, err := h.store.Upload(c.Context(), objectName, file, fileHeader.Size, fileHeader.Header.Get("Content-Type"))
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"error": "failed to upload file"})
	}

	doc.Title = fileHeader.Filename
	doc.FileURL = url
	doc.MimeType = fileHeader.Header.Get("Content-Type")
	doc.Size = fileHeader.Size

	if err := h.uc.UpdateDocument(doc); err != nil {
		return c.Status(500).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(doc)
}

func sanitizeFilename(name string) string {
	// sederhana: hilangkan karakter aneh
	out := make([]rune, 0, len(name))
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' {
			out = append(out, r)
		} else {
			out = append(out, '-')
		}
	}
	return string(out)
}
