package posts

import (
	"gorm.io/gorm"

	postHTTP "venturo-go-skeleton/features/posts/http"
	postModel "venturo-go-skeleton/features/posts/model"
	postRepo "venturo-go-skeleton/features/posts/repository"
	postService "venturo-go-skeleton/features/posts/service"
)

type PostFeature struct {
	PostHandler *postHTTP.PostHandler
}

func NewPostFeature(db *gorm.DB) *PostFeature {
	// Opsional: auto-migrate biar aman kalau tabel belum pas
	_ = db.AutoMigrate(&postModel.Post{})

	repo := postRepo.NewPostRepository(db)
	svc := postService.NewPostService(repo)
	h := postHTTP.NewPostHandler(svc)

	return &PostFeature{
		PostHandler: h,
	}
}
