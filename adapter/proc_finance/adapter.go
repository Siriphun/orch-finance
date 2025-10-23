package proc_finance

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"github.com/siriphun/orch-finance/adapter/proc_finance/types"
)

type Adapter struct {
	BaseURL string
}

func NewAdapter(baseURL string) *Adapter {
	return &Adapter{BaseURL: baseURL}
}

func (a *Adapter) CalculateSummary(ctx context.Context, txns []types.Transaction) (*types.SummaryResponse, error) {
	body, _ := json.Marshal(txns)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.BaseURL+"/proc/finance/calculate", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result types.SummaryResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}
