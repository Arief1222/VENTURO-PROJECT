package receiving

import (
	"gorm.io/gorm"

	receivingHTTP "venturo-go-skeleton/features/receiving/http"
	receivingRepo "venturo-go-skeleton/features/receiving/repository"
	receivingService "venturo-go-skeleton/features/receiving/service"
)

type ReceivingFeature struct {
	ReceivingHandler *receivingHTTP.ReceivingHandler
}

func NewReceivingFeature(db *gorm.DB) *ReceivingFeature {
	repo := receivingRepo.NewReceivingRepository(db)
	svc := receivingService.NewReceivingService(repo, db)
	h := receivingHTTP.NewReceivingHandler(svc)

	return &ReceivingFeature{
		ReceivingHandler: h,
	}
}
