package issuing

import (
	"gorm.io/gorm"

	issuingHTTP "venturo-go-skeleton/features/issuing/http"
	issuingRepo "venturo-go-skeleton/features/issuing/repository"
	issuingService "venturo-go-skeleton/features/issuing/service"
)

type IssuingFeature struct {
	IssuingHandler *issuingHTTP.IssuingHandler
}

func NewIssuingFeature(db *gorm.DB) *IssuingFeature {
	repo := issuingRepo.NewIssuingRepository(db)
	svc := issuingService.NewIssuingService(repo, db)
	h := issuingHTTP.NewIssuingHandler(svc)

	return &IssuingFeature{
		IssuingHandler: h,
	}
}
