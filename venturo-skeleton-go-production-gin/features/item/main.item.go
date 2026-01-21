package item

import (
	"gorm.io/gorm"

	itemHTTP    "venturo-go-skeleton/features/item/http"
	itemrepo    "venturo-go-skeleton/features/item/repository"
	itemservice "venturo-go-skeleton/features/item/service"
)

type ItemFeature struct {
	ItemHandler *itemHTTP.ItemHandler
}

func NewItemFeature(db *gorm.DB) *ItemFeature {
	repo := itemrepo.NewItemRepository(db)
	svc  := itemservice.NewItemService(repo)
	h    := itemHTTP.NewItemHandler(svc)

	return &ItemFeature{
		ItemHandler: h,
	}
}
