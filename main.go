package main

import (
	"github.com/siriphun/orch-finance/adapter/proc_finance"
	"github.com/siriphun/orch-finance/app/finance"
	"github.com/siriphun/orch-finance/routes"
)

func main() {
	adapter := proc_finance.NewAdapter("http://localhost:8081")
	orch := finance.NewOrchestrator(adapter)
	handler := finance.NewHandler(orch)

	r := routes.SetupRouter(handler)
	r.Run(":8080") // ORCH RUN ที่ PORT 8080
}
