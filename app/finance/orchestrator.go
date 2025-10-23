package finance

import (
	"context"

	proc "github.com/siriphun/orch-finance/adapter/proc_finance"

	_type "github.com/siriphun/orch-finance/adapter/proc_finance/types"
)

type Orchestrator struct {
	adapter *proc.Adapter
}

func NewOrchestrator(adapter *proc.Adapter) *Orchestrator {
	return &Orchestrator{adapter: adapter}
}

func (o *Orchestrator) CalculateSummary(ctx context.Context, txns []_type.Transaction) (*_type.SummaryResponse, error) {
	return o.adapter.CalculateSummary(ctx, txns)
}
