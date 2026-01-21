package cashier

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	cashierHttp "venturo-go-skeleton/features/cashier/http"
	"venturo-go-skeleton/features/cashier/repository"
	"venturo-go-skeleton/features/cashier/service"
)

func RegisterCashier(r *gin.Engine, db *sql.DB) {
	repo := repository.NewCashierRepository(db)
	svc := service.NewCashierService(repo)
	handler := cashierHttp.NewHandler(svc)

	group := r.Group("/cashier")
	{
		group.POST("/pay", handler.Pay)
	}
}
