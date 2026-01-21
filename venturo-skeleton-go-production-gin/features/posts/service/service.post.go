package service

import (
	"venturo-go-skeleton/features/posts/model"
	"venturo-go-skeleton/features/posts/repository"
)

type PostService interface {
	Create(post *model.Post) error
	GetAll() ([]model.Post, error)
	GetByID(id string) (*model.Post, error)
	Update(post *model.Post) error
	Delete(id string) error
}

type postServiceImpl struct {
	repo repository.PostRepository
}

func NewPostService(repo repository.PostRepository) PostService {
	return &postServiceImpl{repo: repo}
}

func (s *postServiceImpl) Create(post *model.Post) error {
	// nanti kalau mau tambah validasi, taruh di sini
	return s.repo.Create(post)
}

func (s *postServiceImpl) GetAll() ([]model.Post, error) {
	return s.repo.GetAll()
}

func (s *postServiceImpl) GetByID(id string) (*model.Post, error) {
	return s.repo.GetByID(id)
}

func (s *postServiceImpl) Update(post *model.Post) error {
	return s.repo.Update(post)
}

func (s *postServiceImpl) Delete(id string) error {
	return s.repo.Delete(id)
}
