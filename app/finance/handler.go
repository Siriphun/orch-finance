package finance

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/siriphun/orch-finance/adapter/proc_finance/types"
	"github.com/siriphun/orch-finance/app/finance/serializer"
)

type Handler struct {
	orch *Orchestrator
}

func NewHandler(orch *Orchestrator) *Handler {
	return &Handler{orch: orch}
}

func (h *Handler) Calculate(ctx *gin.Context) {
	var req []types.Transaction
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	resp, err := h.orch.CalculateSummary(ctx, req)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, serializer.SummaryResponse{
		Income:  resp.Income,
		Expense: resp.Expense,
		Total:   resp.Total,
	})
}
