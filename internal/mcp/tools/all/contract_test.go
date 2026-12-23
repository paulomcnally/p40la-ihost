// Package all testea el contrato del catálogo completo de tools MCP.
package all

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/api"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/config"
	"github.com/paulomcnally/p40la-ihost/internal/mcp/registry"
)

var updateContracts = flag.Bool("update-contracts", false, "actualiza docs/mcp/tools/contracts.json")

type toolContract struct {
	Name         string               `json:"name"`
	Description  string               `json:"description"`
	InputSchema  any                  `json:"input_schema"`
	OutputSchema any                  `json:"output_schema,omitempty"`
	Annotations  *mcp.ToolAnnotations `json:"annotations,omitempty"`
}

type contractFile struct {
	Version     int            `json:"version"`
	GeneratedBy string         `json:"generated_by"`
	Tools       []toolContract `json:"tools"`
}

// contractAPI satisface api.API para registrar las tools sin llamar al backend.
type contractAPI struct{}

// ReadJSON satisface api.ReadAPI; el test de contrato solo lista tools.
func (contractAPI) ReadJSON(context.Context, string, any) error { return nil }

func (contractAPI) GetService(_ context.Context, id int64) (*api.Service, error) {
	return &api.Service{ID: id, Name: "Servicio Demo"}, nil
}

func (contractAPI) ListBills(context.Context, int64) ([]api.Bill, error) { return nil, nil }

func (contractAPI) GenerateBills(context.Context, int64, api.GenerateRequest) (*api.GenerateResult, error) {
	return &api.GenerateResult{}, nil
}

func (contractAPI) PayBills(context.Context, int64, api.PayRequest) (*api.PayResult, error) {
	return &api.PayResult{}, nil
}

func (contractAPI) PayDebtBill(context.Context, int64, api.DebtBillPayRequest) (*api.DebtBillPayResult, error) {
	return &api.DebtBillPayResult{}, nil
}

func (contractAPI) UpdateDebtBillPaymentReference(context.Context, int64, api.DebtBillPaymentReferenceRequest) (*api.DebtBillPayResult, error) {
	return &api.DebtBillPayResult{}, nil
}

func (contractAPI) UpdateDebtBillPaidAt(context.Context, int64, api.DebtBillPaidAtRequest) (*api.DebtBillPayResult, error) {
	return &api.DebtBillPayResult{}, nil
}

func (contractAPI) CreateSupportRecord(context.Context, api.SupportRecordCreateRequest) (*api.SupportRecord, error) {
	return &api.SupportRecord{}, nil
}

func (contractAPI) UpdateSupportRecord(context.Context, int64, api.SupportRecordUpdateRequest) (*api.SupportRecord, error) {
	return &api.SupportRecord{}, nil
}

func (contractAPI) DeleteSupportRecord(context.Context, int64) error { return nil }

func (contractAPI) PaySupportRecord(context.Context, int64, api.SupportRecordPayRequest) (*api.SupportRecord, error) {
	return &api.SupportRecord{}, nil
}

func (contractAPI) ListHomes(context.Context) ([]api.Home, error) { return nil, nil }

func (contractAPI) CreateHome(context.Context, api.HomeCreateRequest) (*api.Home, error) {
	return &api.Home{}, nil
}

func (contractAPI) UpdateHome(context.Context, int64, api.HomeUpdateRequest) (*api.Home, error) {
	return &api.Home{}, nil
}

func (contractAPI) GetHome(_ context.Context, id int64) (*api.Home, error) {
	return &api.Home{ID: id}, nil
}

func (contractAPI) DeleteHome(context.Context, int64) error { return nil }

func (contractAPI) ListResidentials(context.Context, bool, string) ([]api.Residential, error) {
	return nil, nil
}

func (contractAPI) GetResidential(_ context.Context, id int64) (*api.Residential, error) {
	return &api.Residential{ID: id}, nil
}

func (contractAPI) CreateResidential(context.Context, api.ResidentialRequest) (*api.Residential, error) {
	return &api.Residential{}, nil
}

func (contractAPI) UpdateResidential(context.Context, int64, api.ResidentialRequest) (*api.Residential, error) {
	return &api.Residential{}, nil
}

func (contractAPI) DeleteResidential(context.Context, int64) error { return nil }

func (contractAPI) ListResidentialExpenses(context.Context, api.ResidentialExpenseFilter) (*api.ResidentialExpenseList, error) {
	return &api.ResidentialExpenseList{}, nil
}

func (contractAPI) GetResidentialExpense(_ context.Context, id int64) (*api.ResidentialExpense, error) {
	return &api.ResidentialExpense{ID: id}, nil
}

func (contractAPI) CreateResidentialExpense(context.Context, api.ResidentialExpenseRequest) (*api.ResidentialExpense, error) {
	return &api.ResidentialExpense{}, nil
}

func (contractAPI) UpdateResidentialExpense(context.Context, int64, api.ResidentialExpenseRequest) (*api.ResidentialExpense, error) {
	return &api.ResidentialExpense{}, nil
}

func (contractAPI) DeleteResidentialExpense(context.Context, int64) error { return nil }

func (contractAPI) ListInstitutions(context.Context) ([]api.Institution, error) { return nil, nil }

func (contractAPI) CreateInstitution(context.Context, api.InstitutionCreateRequest) (*api.Institution, error) {
	return &api.Institution{}, nil
}

func (contractAPI) ListBanks(context.Context) ([]api.Bank, error) { return nil, nil }

func (contractAPI) CreateBank(context.Context, api.BankCreateRequest) (*api.Bank, error) {
	return &api.Bank{}, nil
}

func (contractAPI) ListFuelLogs(context.Context, int64) ([]api.AutoFuelLog, error) {
	return nil, nil
}

func (contractAPI) CreateFuelLog(context.Context, int64, api.AutoFuelLogRequest) (*api.AutoFuelLog, error) {
	return &api.AutoFuelLog{}, nil
}

func (contractAPI) UpdateFuelLog(context.Context, int64, int64, api.AutoFuelLogRequest) (*api.AutoFuelLog, error) {
	return &api.AutoFuelLog{}, nil
}

func (contractAPI) DeleteFuelLog(context.Context, int64, int64) error { return nil }

func (contractAPI) ListMileageLogs(context.Context, int64) ([]api.AutoMileageLog, error) {
	return nil, nil
}

func (contractAPI) CreateMileageLog(context.Context, int64, api.AutoMileageLogRequest) (*api.AutoMileageLog, error) {
	return &api.AutoMileageLog{}, nil
}

func (contractAPI) UpdateMileageLog(context.Context, int64, int64, api.AutoMileageLogRequest) (*api.AutoMileageLog, error) {
	return &api.AutoMileageLog{}, nil
}

func (contractAPI) DeleteMileageLog(context.Context, int64, int64) error { return nil }

func (contractAPI) ListCurrencies(context.Context) ([]api.Currency, error) { return nil, nil }

func (contractAPI) ListInstitutionCategories(context.Context) ([]api.InstitutionCategory, error) {
	return nil, nil
}

func (contractAPI) ListServices(context.Context, *int64) ([]api.Service, error) { return nil, nil }

func (contractAPI) CreateService(context.Context, api.ServiceCreateRequest) (*api.Service, error) {
	return &api.Service{}, nil
}

func (contractAPI) ListBankRefs(context.Context) ([]api.BankRef, error) { return nil, nil }

func (contractAPI) ListCurrencyRefs(context.Context) ([]api.CurrencyRef, error) { return nil, nil }

func (contractAPI) ListBankAccounts(context.Context, int64) ([]api.BankAccount, error) {
	return nil, nil
}

func (contractAPI) GetBankAccount(context.Context, int64) (*api.BankAccount, error) {
	return &api.BankAccount{}, nil
}

func (contractAPI) CreateBankAccount(context.Context, int64, api.BankAccountInput) (*api.BankAccount, error) {
	return &api.BankAccount{}, nil
}

func (contractAPI) UpdateBankAccount(context.Context, int64, api.BankAccountInput) (*api.BankAccount, error) {
	return &api.BankAccount{}, nil
}

func (contractAPI) ListCreditCards(context.Context, int64) ([]api.CreditCard, error) {
	return nil, nil
}

func (contractAPI) GetCreditCard(context.Context, int64) (*api.CreditCard, error) {
	return &api.CreditCard{}, nil
}

func (contractAPI) CreateCreditCard(context.Context, int64, api.CreditCardInput) (*api.CreditCard, error) {
	return &api.CreditCard{}, nil
}

func (contractAPI) UpdateCreditCard(context.Context, int64, api.CreditCardInput) (*api.CreditCard, error) {
	return &api.CreditCard{}, nil
}

func (contractAPI) ListAutos(context.Context) ([]api.Auto, error) { return nil, nil }

func (contractAPI) GetAuto(context.Context, int64) (*api.Auto, error) { return &api.Auto{}, nil }

func (contractAPI) CreateAuto(context.Context, api.AutoRequest) (*api.Auto, error) {
	return &api.Auto{}, nil
}

func (contractAPI) UpdateAuto(context.Context, int64, api.AutoRequest) (*api.Auto, error) {
	return &api.Auto{}, nil
}

func (contractAPI) DeleteAuto(context.Context, int64) error { return nil }

func (contractAPI) ListAvailableServices(context.Context, int64) ([]api.AvailableService, error) {
	return nil, nil
}

func (contractAPI) CreateMaintenance(context.Context, int64, api.MaintenanceRequest) (*api.Maintenance, error) {
	return &api.Maintenance{}, nil
}

func (contractAPI) GetMaintenance(context.Context, int64, int64) (*api.Maintenance, error) {
	return &api.Maintenance{}, nil
}

func (contractAPI) CreateMaintenanceItem(context.Context, int64, int64, api.MaintenanceItemRequest) (*api.MaintenanceItem, error) {
	return &api.MaintenanceItem{}, nil
}

func (contractAPI) ListMaintenances(context.Context, int64) (*api.MaintenanceList, error) {
	return &api.MaintenanceList{}, nil
}

func (contractAPI) UpdateMaintenance(context.Context, int64, int64, api.MaintenanceRequest) (*api.Maintenance, error) {
	return &api.Maintenance{}, nil
}

func (contractAPI) DeleteMaintenance(context.Context, int64, int64) error { return nil }

func (contractAPI) ListClaims(context.Context, int64) ([]api.Claim, error) { return nil, nil }

func (contractAPI) GetClaim(context.Context, int64, int64) (*api.ClaimDetail, error) {
	return &api.ClaimDetail{}, nil
}

func (contractAPI) CreateClaim(context.Context, int64, api.ClaimRequest) (*api.ClaimDetail, error) {
	return &api.ClaimDetail{}, nil
}

func (contractAPI) UpdateClaim(context.Context, int64, int64, api.ClaimRequest) (*api.ClaimDetail, error) {
	return &api.ClaimDetail{}, nil
}

func (contractAPI) DeleteClaim(context.Context, int64, int64) error { return nil }

func (contractAPI) ListClaimEvents(context.Context, int64, int64) ([]api.ClaimEvent, error) {
	return nil, nil
}

func (contractAPI) GetClaimEvent(context.Context, int64, int64, int64) (*api.ClaimEvent, error) {
	return &api.ClaimEvent{}, nil
}

func (contractAPI) CreateClaimEvent(context.Context, int64, int64, api.ClaimEventRequest) (*api.ClaimEvent, error) {
	return &api.ClaimEvent{}, nil
}

func (contractAPI) UpdateClaimEvent(context.Context, int64, int64, int64, api.ClaimEventRequest) (*api.ClaimEvent, error) {
	return &api.ClaimEvent{}, nil
}

func (contractAPI) DeleteClaimEvent(context.Context, int64, int64, int64) error { return nil }

func (contractAPI) ListClaimEventAttachments(context.Context, int64, int64, int64) ([]api.ClaimEventAttachment, error) {
	return nil, nil
}

func (contractAPI) AddClaimEventAttachment(context.Context, int64, int64, int64, string, []byte) (*api.ClaimEventAttachment, error) {
	return &api.ClaimEventAttachment{}, nil
}

func (contractAPI) DeleteClaimEventAttachment(context.Context, int64, int64, int64, int64) error {
	return nil
}

func (contractAPI) CreateInspection(context.Context, int64, api.InspectionRequest) (*api.Inspection, error) {
	return &api.Inspection{}, nil
}

func (contractAPI) IgnoreInspection(context.Context, int64, api.InspectionIgnoreRequest) (*api.Inspection, error) {
	return &api.Inspection{}, nil
}

func (contractAPI) ListInspections(context.Context, int64) (*api.InspectionList, error) {
	return &api.InspectionList{}, nil
}

func (contractAPI) ListInsurances(context.Context, int64) ([]api.InsuranceDetail, error) {
	return nil, nil
}

func (contractAPI) CreateInsurance(context.Context, int64, api.InsuranceRequest) (*api.Insurance, error) {
	return &api.Insurance{}, nil
}

func (contractAPI) ListHomeMaintenances(context.Context, int64, api.HomeMaintenanceFilter) (*api.HomeMaintenanceList, error) {
	return &api.HomeMaintenanceList{}, nil
}

func (contractAPI) GetHomeMaintenance(context.Context, int64, int64) (*api.HomeMaintenance, error) {
	return &api.HomeMaintenance{}, nil
}

func (contractAPI) CreateHomeMaintenance(context.Context, int64, api.HomeMaintenanceRequest) (*api.HomeMaintenance, error) {
	return &api.HomeMaintenance{}, nil
}

func (contractAPI) UpdateHomeMaintenance(context.Context, int64, int64, api.HomeMaintenanceUpdateRequest) (*api.HomeMaintenance, error) {
	return &api.HomeMaintenance{}, nil
}

func (contractAPI) CreateHomeMaintenanceItem(context.Context, int64, int64, api.HomeMaintenanceItemRequest) (*api.HomeMaintenanceItem, error) {
	return &api.HomeMaintenanceItem{}, nil
}

func (contractAPI) UpdateHomeMaintenanceItem(context.Context, int64, int64, int64, api.HomeMaintenanceItemRequest) (*api.HomeMaintenanceItem, error) {
	return &api.HomeMaintenanceItem{}, nil
}

func (contractAPI) DeleteHomeMaintenanceItem(context.Context, int64, int64, int64) error {
	return nil
}

func (contractAPI) MoveHomeMaintenanceItems(context.Context, int64, int64, api.HomeMaintenanceMoveRequest) (*api.HomeMaintenanceMoveResult, error) {
	return &api.HomeMaintenanceMoveResult{}, nil
}

func (contractAPI) ListHomeWorkRequests(context.Context, int64, api.HomeWorkRequestFilter) (*api.HomeWorkRequestList, error) {
	return &api.HomeWorkRequestList{}, nil
}

func (contractAPI) GetHomeWorkRequest(context.Context, int64, int64) (*api.HomeWorkRequest, error) {
	return &api.HomeWorkRequest{}, nil
}

func (contractAPI) CreateHomeWorkRequest(context.Context, int64, api.HomeWorkRequestRequest) (*api.HomeWorkRequest, error) {
	return &api.HomeWorkRequest{}, nil
}

func (contractAPI) UpdateHomeWorkRequest(context.Context, int64, int64, api.HomeWorkRequestRequest) (*api.HomeWorkRequest, error) {
	return &api.HomeWorkRequest{}, nil
}

func (contractAPI) ConvertHomeWorkRequest(context.Context, int64, int64, api.HomeWorkRequestConvertRequest) (*api.HomeWorkRequestConvertResult, error) {
	return &api.HomeWorkRequestConvertResult{}, nil
}

func (contractAPI) SetHomeWorkRequestStatus(context.Context, int64, int64, api.HomeWorkRequestStatusRequest) (*api.HomeWorkRequest, error) {
	return &api.HomeWorkRequest{}, nil
}

func (contractAPI) CreateHomeWorkRequestUploadLink(context.Context, int64, int64, api.HomeWorkRequestUploadLinkRequest) (*api.HomeWorkRequestUploadLink, error) {
	return &api.HomeWorkRequestUploadLink{}, nil
}

func (contractAPI) AddHomeWorkRequestEvidence(context.Context, int64, int64, string, []byte) (*api.HomeWorkRequestEvidenceResult, error) {
	return &api.HomeWorkRequestEvidenceResult{}, nil
}

func (contractAPI) DeleteHomeWorkRequestAttachment(context.Context, int64, int64, int64) error {
	return nil
}

func (contractAPI) ListCategoryGroups(context.Context) ([]api.CategoryGroup, error) {
	return nil, nil
}

func (contractAPI) ListAccounts(context.Context) ([]api.Account, error) { return nil, nil }

func (contractAPI) ListTransactions(context.Context, int, int) ([]api.Transaction, error) {
	return nil, nil
}

func (contractAPI) MonthView(context.Context, int, int) (*api.MonthView, error) {
	return &api.MonthView{}, nil
}

func (contractAPI) CreateTransaction(context.Context, api.TransactionRequest) (*api.Transaction, error) {
	return &api.Transaction{}, nil
}

func (contractAPI) GetTransaction(context.Context, int64) (*api.Transaction, error) {
	return &api.Transaction{}, nil
}

func (contractAPI) UpdateTransaction(context.Context, int64, api.TransactionRequest) (*api.Transaction, error) {
	return &api.Transaction{}, nil
}

func (contractAPI) DeleteTransaction(context.Context, int64) error { return nil }

func (contractAPI) ListTransactionsByDocumentRef(context.Context, string) ([]api.Transaction, error) {
	return nil, nil
}

func (contractAPI) ListHomeDeviceTypes(context.Context) ([]api.HomeDeviceType, error) {
	return nil, nil
}

func (contractAPI) CreateHomeDeviceType(context.Context, api.HomeDeviceTypeRequest) (*api.HomeDeviceType, error) {
	return &api.HomeDeviceType{}, nil
}

func (contractAPI) ListHomeDevices(context.Context, int64, api.HomeDeviceFilter) (*api.HomeDeviceList, error) {
	return &api.HomeDeviceList{}, nil
}

func (contractAPI) GetHomeDevice(context.Context, int64, int64) (*api.HomeDevice, error) {
	return &api.HomeDevice{}, nil
}

func (contractAPI) CreateHomeDevice(context.Context, int64, api.HomeDeviceRequest) (*api.HomeDevice, error) {
	return &api.HomeDevice{}, nil
}

func (contractAPI) UpdateHomeDevice(context.Context, int64, int64, api.HomeDeviceRequest) (*api.HomeDevice, error) {
	return &api.HomeDevice{}, nil
}

func (contractAPI) DeleteHomeDevice(context.Context, int64, int64) error { return nil }

func (contractAPI) SetHomeDeviceStatus(context.Context, int64, int64, string) (*api.HomeDevice, error) {
	return &api.HomeDevice{}, nil
}

// TestToolContracts congela el contrato visible de tools/list para todo el
// catálogo: nombres, descripciones, esquemas y anotaciones. Un cambio
// intencional se acepta con:
//
//	go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts
func TestToolContracts(t *testing.T) {
	server := mcp.NewServer(&mcp.Implementation{Name: "p40la-mcp-contract", Version: "test"}, nil)
	reg := &registry.Registry{}
	Register(reg, contractAPI{}, config.Config{Timezone: "UTC", Location: time.UTC})
	reg.Mount(server)

	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("conectar server: %v", err)
	}
	defer serverSession.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "p40la-mcp-contract-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("conectar cliente: %v", err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list: %v", err)
	}

	contracts := make([]toolContract, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		contract := toolContract{
			Name:        tool.Name,
			Description: tool.Description,
			Annotations: tool.Annotations,
		}
		if tool.InputSchema != nil {
			contract.InputSchema = tool.InputSchema
		}
		if tool.OutputSchema != nil {
			contract.OutputSchema = tool.OutputSchema
		}
		contracts = append(contracts, contract)
	}
	sort.Slice(contracts, func(i, j int) bool { return contracts[i].Name < contracts[j].Name })

	got := contractFile{
		Version:     1,
		GeneratedBy: "go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts",
		Tools:       contracts,
	}
	path := filepath.Join("..", "..", "..", "..", "docs", "mcp", "tools", "contracts.json")

	if *updateContracts {
		encoded, err := json.MarshalIndent(got, "", "  ")
		if err != nil {
			t.Fatalf("codificar contrato: %v", err)
		}
		encoded = append(encoded, '\n')
		if err := os.WriteFile(path, encoded, 0o644); err != nil {
			t.Fatalf("escribir contrato: %v", err)
		}
		return
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("leer contrato %s: %v (generalo con -update-contracts)", path, err)
	}
	var want contractFile
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatalf("decodificar contrato: %v", err)
	}

	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("codificar contrato generado: %v", err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("codificar contrato esperado: %v", err)
	}
	if !bytes.Equal(gotJSON, wantJSON) {
		t.Fatalf("el contrato de tools/list cambió.\n"+
			"Revisá el diff y, si es intencional, regenerá con:\n"+
			"  go test ./internal/mcp/tools/all -run TestToolContracts -update-contracts\n\n"+
			"--- generado ---\n%s\n--- esperado ---\n%s", gotJSON, wantJSON)
	}
}
