package usecase

import (
	"manggalakec/internal/entity"
	"manggalakec/internal/repository"
)

type Usecase struct {
	repo *repository.Repo
}

func New(repo *repository.Repo) *Usecase {
	return &Usecase{repo}
}

// Profile
func (u *Usecase) GetProfile() (*entity.Profile, error) {
	return u.repo.GetProfile()
}

func (u *Usecase) UpsertProfile(p *entity.Profile) error {
	return u.repo.UpsertProfile(p)
}

// Activities
func (u *Usecase) ListActivities() ([]entity.Activity, error) {
	return u.repo.ListActivities()
}

func (u *Usecase) CreateActivity(a *entity.Activity) error {
	return u.repo.CreateActivity(a)
}

func (u *Usecase) UpdateActivity(a *entity.Activity) error {
	return u.repo.UpdateActivity(a)
}

func (u *Usecase) DeleteActivity(id uint) error {
	return u.repo.DeleteActivity(id)
}

func (u *Usecase) CreateActivityPhoto(p *entity.ActivityPhoto) error {
	return u.repo.CreateActivityPhoto(p)
}

func (u *Usecase) ListActivityPhotos(activityID uint) ([]entity.ActivityPhoto, error) {
	return u.repo.ListActivityPhotos(activityID)
}

func (u *Usecase) GetActivity(id uint) (*entity.Activity, error) {
	return u.repo.GetActivity(id)
}

// Documents
func (u *Usecase) ListDocuments() ([]entity.Document, error) {
	return u.repo.ListDocuments()
}

func (u *Usecase) GetDocument(id uint) (*entity.Document, error) {
	return u.repo.GetDocument(id)
}

func (u *Usecase) CreateDocument(d *entity.Document) error {
	return u.repo.CreateDocument(d)
}

func (u *Usecase) UpdateDocument(d *entity.Document) error {
	return u.repo.UpdateDocument(d)
}

func (u *Usecase) DeleteDocument(id uint) error {
	return u.repo.DeleteDocument(id)
}

// Users
func (u *Usecase) GetUserByUsername(username string) (*entity.User, error) {
	return u.repo.GetUserByUsername(username)
}

func (u *Usecase) CreateUser(uo *entity.User) error {
	return u.repo.CreateUser(uo)
}
