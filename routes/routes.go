package routes

import (
	"github.com/siriphun/orch-finance/app/finance"

	"github.com/gin-gonic/gin"
)

func SetupRouter(financeHandler *finance.Handler) *gin.Engine {
	r := gin.Default()
	api := r.Group("/orch/finance")
	{
		api.POST("/calculate", financeHandler.Calculate)
	}
	return r
}
