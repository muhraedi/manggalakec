package repository

import (
	"manggalakec/internal/entity"

	"gorm.io/gorm"
)

type Repo struct {
	DB *gorm.DB
}

func New(db *gorm.DB) *Repo {
	return &Repo{DB: db}
}

// Profile
func (r *Repo) GetProfile() (*entity.Profile, error) {
	var p entity.Profile
	if err := r.DB.First(&p).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *Repo) UpsertProfile(p *entity.Profile) error {
	if p.ID == 0 {
		return r.DB.Create(p).Error
	}
	return r.DB.Save(p).Error
}

// Activities
func (r *Repo) ListActivities() ([]entity.Activity, error) {
	var a []entity.Activity
	err := r.DB.Order("created_at desc").Find(&a).Error
	return a, err
}

func (r *Repo) CreateActivity(a *entity.Activity) error {
	return r.DB.Create(a).Error
}

func (r *Repo) UpdateActivity(a *entity.Activity) error {
	return r.DB.Save(a).Error
}

func (r *Repo) DeleteActivity(id uint) error {
	return r.DB.Delete(&entity.Activity{}, id).Error
}

func (r *Repo) CreateActivityPhoto(p *entity.ActivityPhoto) error {
	return r.DB.Create(p).Error
}

func (r *Repo) ListActivityPhotos(activityID uint) ([]entity.ActivityPhoto, error) {
	var photos []entity.ActivityPhoto
	err := r.DB.Where("activity_id = ?", activityID).Find(&photos).Error
	return photos, err
}

func (r *Repo) GetActivity(id uint) (*entity.Activity, error) {
	var a entity.Activity
	if err := r.DB.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// Documents
func (r *Repo) ListDocuments() ([]entity.Document, error) {
	var d []entity.Document
	err := r.DB.Order("created_at desc").Find(&d).Error
	return d, err
}

func (r *Repo) GetDocument(id uint) (*entity.Document, error) {
	var d entity.Document
	err := r.DB.First(&d, id).Error
	return &d, err
}

func (r *Repo) CreateDocument(d *entity.Document) error {
	return r.DB.Create(d).Error
}

func (r *Repo) UpdateDocument(d *entity.Document) error {
	return r.DB.Save(d).Error
}

func (r *Repo) DeleteDocument(id uint) error {
	return r.DB.Delete(&entity.Document{}, id).Error
}

// Users
func (r *Repo) GetUserByUsername(username string) (*entity.User, error) {
	var u entity.User
	if err := r.DB.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *Repo) CreateUser(u *entity.User) error {
	return r.DB.Create(u).Error
}
