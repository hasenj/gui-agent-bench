package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSampleTripBalancesAndSettlement(t *testing.T) {
	trip := SampleTrip()
	if trip.Name != "Kyoto Weekend" {
		t.Fatalf("unexpected trip name: %q", trip.Name)
	}
	if len(trip.Participants) != 4 || len(trip.Expenses) != 6 {
		t.Fatalf("expected 4 participants and 6 expenses, got %d and %d", len(trip.Participants), len(trip.Expenses))
	}
	if got := trip.TotalSpend(); got != 155200 {
		t.Fatalf("expected total spend 155200, got %d", got)
	}

	balances := ComputeBalances(trip)
	wantNet := map[string]int64{
		"Ken":  45000,
		"Yuki": 8400,
		"Maya": -21600,
		"Alex": -31800,
	}
	var sumNet int64
	for _, b := range balances {
		sumNet += b.Net
		if b.Net != wantNet[b.Name] {
			t.Errorf("%s net = %d, want %d (paid=%d, share=%d)", b.Name, b.Net, wantNet[b.Name], b.Paid, b.Share)
		}
	}
	if sumNet != 0 {
		t.Fatalf("sum of net balances = %d, want 0", sumNet)
	}

	transfers := ComputeSettlement(balances)
	if len(transfers) != 3 {
		t.Fatalf("expected 3 transfers, got %d: %+v", len(transfers), transfers)
	}

	// Verify applying transfers settles every person to 0.
	netAfter := make(map[string]int64)
	for _, b := range balances {
		netAfter[b.Name] = b.Net
	}
	for _, tr := range transfers {
		if tr.Amount <= 0 {
			t.Fatalf("non-positive transfer: %+v", tr)
		}
		netAfter[tr.From] += tr.Amount
		netAfter[tr.To] -= tr.Amount
	}
	for name, rem := range netAfter {
		if rem != 0 {
			t.Errorf("after settlement %s still has net %d", name, rem)
		}
	}
}

func TestMinimumTransfersSubsetPartition(t *testing.T) {
	// Two independent zero-sum pairs: A(-100), B(+100), C(-50), D(+50) -> 2 transfers, not 3.
	balances := []PersonBalance{
		{Name: "A", Net: -100},
		{Name: "B", Net: 100},
		{Name: "C", Net: -50},
		{Name: "D", Net: 50},
	}
	transfers := ComputeSettlement(balances)
	if len(transfers) != 2 {
		t.Fatalf("expected optimal 2 transfers, got %d: %+v", len(transfers), transfers)
	}

	// Disjoint 2-subset case where greedy would pick 3 transfers:
	// Debtors: A(-70), B(-30), C(-20); Creditors: X(+50), Y(+70)
	// Exact subsets: {A(-70), Y(+70)} -> 1 transfer, {B(-30), C(-20), X(+50)} -> 2 transfers = 3 total.
	balances2 := []PersonBalance{
		{Name: "A", Net: -70},
		{Name: "B", Net: -30},
		{Name: "C", Net: -20},
		{Name: "X", Net: 50},
		{Name: "Y", Net: 70},
	}
	transfers2 := ComputeSettlement(balances2)
	if len(transfers2) != 3 {
		t.Fatalf("expected optimal 3 transfers, got %d: %+v", len(transfers2), transfers2)
	}
}

func TestPersistenceAndMutations(t *testing.T) {
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "trip.json")
	store := NewStore(path)

	var copied string
	state := NewAppState(store, func(txt string) bool {
		copied = txt
		return true
	})

	// Add participant validation (duplicate & empty)
	state.newParticipantName.Set("  ")
	state.AddParticipant()
	if state.participantErrText.Get() == "" {
		t.Fatal("expected error for empty participant name")
	}
	state.newParticipantName.Set("ken")
	state.AddParticipant()
	if state.participantErrText.Get() == "" {
		t.Fatal("expected error for duplicate participant name")
	}

	// Add valid participant Hana
	state.newParticipantName.Set("Hana")
	state.AddParticipant()
	if len(state.trip.Participants) != 5 {
		t.Fatalf("expected 5 participants, got %d", len(state.trip.Participants))
	}

	// Cannot remove Ken (has expenses), can remove Hana (0 expenses)
	if CanRemoveParticipant(state.trip, "Ken") {
		t.Fatal("Ken should not be removable")
	}
	if !CanRemoveParticipant(state.trip, "Hana") {
		t.Fatal("Hana should be removable")
	}

	// Add an expense via the modal form state
	state.OpenAddExpenseModal()
	state.formDescription.Set("Ramen Night")
	state.formAmount.Set("5000")
	state.formCategory.Set(string(CategoryFood))
	state.formPayer.Set("Hana")
	if err := state.SaveExpenseFromForm(); err != nil {
		t.Fatalf("unexpected error saving expense: %v", err)
	}
	if len(state.trip.Expenses) != 7 {
		t.Fatalf("expected 7 expenses, got %d", len(state.trip.Expenses))
	}
	if CanRemoveParticipant(state.trip, "Hana") {
		t.Fatal("Hana should not be removable after paying for an expense")
	}

	// Reload from disk and verify persistence
	reloaded, err := store.Load()
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if len(reloaded.Participants) != 5 || len(reloaded.Expenses) != 7 {
		t.Fatalf("persisted state mismatch: %d participants, %d expenses", len(reloaded.Participants), len(reloaded.Expenses))
	}

	// Verify settlement summary copy
	state.CopySettlementSummary()
	if !strings.Contains(copied, "Kyoto Weekend") || !strings.Contains(copied, "Minimum Transfers to Settle") {
		t.Fatalf("unexpected settlement summary: %q", copied)
	}

	// Verify Reset Sample
	state.ResetSample()
	if len(state.trip.Participants) != 4 || len(state.trip.Expenses) != 6 {
		t.Fatalf("reset sample failed: %d participants, %d expenses", len(state.trip.Participants), len(state.trip.Expenses))
	}
}

func TestHeadlessRenderLightAndDark(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(filepath.Join(tmpDir, "trip.json"))
	state := NewAppState(store, func(string) bool { return true })

	renderMode := func(dark bool, outPath string) {
		state.SetDarkMode(dark)
		theme := state.currentTheme()
		const logicalW, logicalH = 1280, 860
		const scale = 2
		r, err := fluidui.NewRenderer(logicalW*scale, logicalH*scale, scale, theme)
		if err != nil {
			t.Fatalf("NewRenderer failed: %v", err)
		}
		defer r.Close()

		ui := fluidui.NewUI()
		ui.SetRendererMeasurer(r)
		if err := ui.AddTree(BuildRoot(state)); err != nil {
			t.Fatalf("AddTree failed: %v", err)
		}
		// Run layout + flush passes so reactive bindings and virtualized Lists materialize all visible rows.
		viewport := fluidui.Rect{W: logicalW, H: logicalH}
		for i := 0; i < 3; i++ {
			ui.Flush()
			if err := ui.Layout(viewport); err != nil {
				t.Fatalf("Layout failed: %v", err)
			}
		}
		r.Clear()
		ui.Draw(r)
		r.Flush()

		img := r.Image()
		if img == nil || img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
			t.Fatalf("empty rendered image")
		}
		if outPath != "" {
			if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
				t.Fatalf("mkdir failed: %v", err)
			}
			f, err := os.Create(outPath)
			if err != nil {
				t.Fatalf("create png failed: %v", err)
			}
			defer f.Close()
			if err := png.Encode(f, img); err != nil {
				t.Fatalf("png encode failed: %v", err)
			}
		}
	}

	captureDir := os.Getenv("SPLITTRIP_CAPTURE_DIR")
	lightPath, darkPath := "", ""
	if captureDir != "" {
		lightPath = filepath.Join(captureDir, "light.png")
		darkPath = filepath.Join(captureDir, "dark.png")
	}

	renderMode(false, lightPath)
	renderMode(true, darkPath)
}

func TestCustomSplitRemainderValidationAndModalRender(t *testing.T) {
	tmpDir := t.TempDir()
	store := NewStore(filepath.Join(tmpDir, "trip.json"))
	state := NewAppState(store, func(string) bool { return true })

	state.OpenAddExpenseModal()
	state.formDescription.Set("Izakaya")
	state.formAmount.Set("10000")
	state.formSplitMode.Set(string(SplitCustom))

	// Assign 7000 out of 10000 -> remainder 3000 should fail validation.
	state.splitMembers[0].AmountText.Set("4000")
	state.splitMembers[1].AmountText.Set("3000")
	state.splitMembers[2].AmountText.Set("0")
	state.splitMembers[3].AmountText.Set("0")

	if !strings.Contains(state.formRemainderText.Get(), "¥3,000 remaining") {
		t.Fatalf("expected ¥3,000 remaining preview, got %q", state.formRemainderText.Get())
	}
	if err := state.SaveExpenseFromForm(); err == nil {
		t.Fatal("expected validation error when custom shares do not sum to total")
	}

	// Render the open dialog headlessly to ensure no layout errors.
	r, err := fluidui.NewRenderer(1280, 860, 1, state.currentTheme())
	if err != nil {
		t.Fatalf("NewRenderer failed: %v", err)
	}
	defer r.Close()
	ui := fluidui.NewUI()
	ui.SetRendererMeasurer(r)
	if err := ui.AddTree(BuildRoot(state)); err != nil {
		t.Fatalf("AddTree failed: %v", err)
	}
	for i := 0; i < 3; i++ {
		ui.Flush()
		if err := ui.Layout(fluidui.Rect{W: 1280, H: 860}); err != nil {
			t.Fatalf("Layout with open dialog failed: %v", err)
		}
	}
	r.Clear()
	ui.Draw(r)
	r.Flush()

	// Auto-fill even -> exact match -> save succeeds.
	state.AutoFillEvenCustom()
	if !strings.Contains(state.formRemainderText.Get(), "Exact match") {
		t.Fatalf("expected Exact match after AutoFillEvenCustom, got %q", state.formRemainderText.Get())
	}
	if err := state.SaveExpenseFromForm(); err != nil {
		t.Fatalf("expected save to succeed after auto-fill, got %v", err)
	}
	if len(state.trip.Expenses) != 7 {
		t.Fatalf("expected 7 expenses, got %d", len(state.trip.Expenses))
	}
}
