package autos

import (
	"context"
	"testing"

	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
)

func TestAutoRentalsList(t *testing.T) {
	f := &fakeAPI{rentals: []api.AutoRental{{ID: 1, AutoID: 3, StartDate: "2026-01-30", EndDate: "2026-02-02", Days: 4, Total: 400}}}
	tool := newToolset(f, true)
	result, output, err := tool.autoRentalsList(context.Background(), nil, AutoRentalsListInput{AutoID: 3})
	if err != nil || result.IsError {
		t.Fatalf("list: err=%v result=%#v", err, result)
	}
	out := output.(map[string]any)
	if out["count"] != 1 || out["auto_id"] != int64(3) {
		t.Fatalf("output = %#v", out)
	}
}

func TestAutoRentalsCreateDryRunAndWrite(t *testing.T) {
	f := &fakeAPI{}
	tool := newToolset(f, true)

	result, output, err := tool.autoRentalsCreate(context.Background(), nil, AutoRentalsCreateInput{
		AutoID: 1, StartDate: "2026-01-30", EndDate: "2026-02-02", DailyAmount: 100, CurrencyID: 1,
	})
	if err != nil || result.IsError {
		t.Fatalf("dry-run: err=%v result=%#v", err, result)
	}
	if output.(map[string]any)["status"] != "planned" || f.rentalReq != nil {
		t.Fatalf("dry-run output=%v req=%v", output, f.rentalReq)
	}

	dryRun := false
	result, output, err = tool.autoRentalsCreate(context.Background(), nil, AutoRentalsCreateInput{
		AutoID: 1, StartDate: "2026-01-30", EndDate: "2026-02-02", DailyAmount: 100, CurrencyID: 1,
		Status: "paid", DryRun: &dryRun,
	})
	if err != nil || result.IsError {
		t.Fatalf("write: err=%v result=%#v", err, result)
	}
	if output.(map[string]any)["status"] != "created" || f.rentalReq == nil || f.rentalReq.Status != "paid" {
		t.Fatalf("write output=%v req=%v", output, f.rentalReq)
	}
}

func TestAutoRentalsUpdateMergesAndDelete(t *testing.T) {
	f := &fakeAPI{rentals: []api.AutoRental{{
		ID: 9, AutoID: 1, StartDate: "2026-01-30", EndDate: "2026-02-02", DailyAmount: 100, CurrencyID: 1, Status: "pending",
	}}}
	tool := newToolset(f, true)
	amount := 150.0
	dryRun := false
	result, output, err := tool.autoRentalsUpdate(context.Background(), nil, AutoRentalsUpdateInput{
		AutoID: 1, RentalID: 9, DailyAmount: &amount, DryRun: &dryRun,
	})
	if err != nil || result.IsError {
		t.Fatalf("update: err=%v result=%#v", err, result)
	}
	if output.(map[string]any)["status"] != "updated" || f.rentalReq == nil || f.rentalReq.DailyAmount != 150 ||
		f.rentalReq.StartDate != "2026-01-30" || f.rentalReq.Status != "pending" {
		t.Fatalf("update output=%v req=%v", output, f.rentalReq)
	}

	result, output, err = tool.autoRentalsDelete(context.Background(), nil, AutoRentalsDeleteInput{
		AutoID: 1, RentalID: 9, DryRun: &dryRun,
	})
	if err != nil || result.IsError {
		t.Fatalf("delete: err=%v result=%#v", err, result)
	}
	if output.(map[string]any)["status"] != "deleted" || f.rentalDeleted == nil || *f.rentalDeleted != 9 {
		t.Fatalf("delete output=%v deleted=%v", output, f.rentalDeleted)
	}
}

func TestAutoRentalsValidation(t *testing.T) {
	tool := newToolset(&fakeAPI{}, true)
	result, _, _ := tool.autoRentalsCreate(context.Background(), nil, AutoRentalsCreateInput{
		AutoID: 1, StartDate: "2026-02-05", EndDate: "2026-02-01", DailyAmount: 100, CurrencyID: 1,
	})
	if !result.IsError {
		t.Fatal("rango invertido debería fallar")
	}
	result, _, _ = tool.autoRentalsCreate(context.Background(), nil, AutoRentalsCreateInput{
		AutoID: 1, StartDate: "2026-02-01", EndDate: "2026-02-02", DailyAmount: 100, CurrencyID: 1, Status: "broken",
	})
	if !result.IsError {
		t.Fatal("status inválido debería fallar")
	}
}

func TestAutosFinanceSummary(t *testing.T) {
	f := &fakeAPI{finance: &api.AutoFinanceSummary{
		Year: 2026, Month: 1,
		Autos: []api.AutoFinanceRow{{AutoID: 1, Name: "Toyota Demo", Income: []api.AutoFinanceMoney{{Currency: "NIO", Amount: 200}}}},
	}}
	tool := newToolset(f, true)
	year, month := 2026, 1
	result, output, err := tool.autosFinanceSummary(context.Background(), nil, AutoFinanceSummaryInput{Year: &year, Month: &month})
	if err != nil || result.IsError {
		t.Fatalf("summary: err=%v result=%#v", err, result)
	}
	summary := output.(*api.AutoFinanceSummary)
	if summary.Year != 2026 || len(summary.Autos) != 1 || summary.Autos[0].Income[0].Amount != 200 {
		t.Fatalf("summary = %#v", summary)
	}
}
