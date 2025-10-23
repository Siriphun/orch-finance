package types

type Transaction struct {
	Type   string  `json:"type"`
	Amount float64 `json:"amount"`
}

type SummaryResponse struct {
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Total   float64 `json:"total"`
}
