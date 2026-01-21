package repository

import (
	"venturo-go-skeleton/features/posts/model"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PostRepository interface {
	Create(post *model.Post) error
	GetAll() ([]model.Post, error)
	GetByID(id string) (*model.Post, error)
	Update(post *model.Post) error
	Delete(id string) error
}

type postRepositoryImpl struct {
	db *gorm.DB
}

func NewPostRepository(db *gorm.DB) PostRepository {
	return &postRepositoryImpl{db: db}
}

func (r *postRepositoryImpl) Create(post *model.Post) error {
	return r.db.Create(post).Error
}

func (r *postRepositoryImpl) GetAll() ([]model.Post, error) {
	var posts []model.Post
	err := r.db.Find(&posts).Error
	return posts, err
}

func (r *postRepositoryImpl) GetByID(id string) (*model.Post, error) {
	var post model.Post
	if err := r.db.First(&post, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &post, nil
}

func (r *postRepositoryImpl) Update(post *model.Post) error {
	return r.db.Model(&model.Post{}).Where("id = ?", post.ID).Updates(post).Error
}

func (r *postRepositoryImpl) Delete(id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	return r.db.Delete(&model.Post{}, "id = ?", uid).Error
}
