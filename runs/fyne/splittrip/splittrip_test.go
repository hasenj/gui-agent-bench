package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
)

func TestSeedTripBalancesAndSettlement(t *testing.T) {
	trip := SeedTrip()
	if trip.Name != "Kyoto Weekend" {
		t.Fatalf("expected trip name Kyoto Weekend, got %q", trip.Name)
	}
	if len(trip.Participants) != 4 {
		t.Fatalf("expected 4 participants, got %d", len(trip.Participants))
	}
	if len(trip.Expenses) != 6 {
		t.Fatalf("expected 6 expenses, got %d", len(trip.Expenses))
	}
	if got := trip.TotalSpend(); got != 99600 {
		t.Fatalf("expected total spend 99600, got %d", got)
	}

	balances := ComputeBalances(trip)
	want := map[string]PersonBalance{
		"Ken":  {Name: "Ken", Paid: 51600, FairShare: 25300, Net: 26300},
		"Yuki": {Name: "Yuki", Paid: 27600, FairShare: 25500, Net: 2100},
		"Maya": {Name: "Maya", Paid: 15600, FairShare: 23900, Net: -8300},
		"Alex": {Name: "Alex", Paid: 4800, FairShare: 24900, Net: -20100},
	}

	var netSum int64
	for _, b := range balances {
		netSum += b.Net
		exp, ok := want[b.Name]
		if !ok {
			t.Fatalf("unexpected participant %q", b.Name)
		}
		if b != exp {
			t.Errorf("balance for %s = %+v, want %+v", b.Name, b, exp)
		}
	}
	if netSum != 0 {
		t.Fatalf("net balances must sum to 0, got %d", netSum)
	}

	transfers := ComputeSettlement(balances)
	if len(transfers) != 3 {
		t.Fatalf("expected 3 transfers, got %d: %+v", len(transfers), transfers)
	}

	// Verify transfers settle every balance to exact zero.
	checkBalancesAfterTransfers(t, balances, transfers)

	if transfers[0] != (Transfer{From: "Alex", To: "Ken", Amount: 20100}) {
		t.Errorf("transfer[0] = %+v, want Alex->Ken 20100", transfers[0])
	}
	if transfers[1] != (Transfer{From: "Maya", To: "Ken", Amount: 6200}) {
		t.Errorf("transfer[1] = %+v, want Maya->Ken 6200", transfers[1])
	}
	if transfers[2] != (Transfer{From: "Maya", To: "Yuki", Amount: 2100}) {
		t.Errorf("transfer[2] = %+v, want Maya->Yuki 2100", transfers[2])
	}
}

func TestOptimalMinimumTransfers(t *testing.T) {
	// Classic case where naive largest-debtor/largest-creditor greedy produces 4 transfers,
	// while optimal zero-sum subset partitioning finds 3 transfers:
	// Subset A: {A: -5000, B: +3000, C: +2000} -> 2 transfers
	// Subset B: {D: -4000, E: +4000} -> 1 transfer
	balances := []PersonBalance{
		{Name: "A", Net: -5000},
		{Name: "B", Net: 3000},
		{Name: "C", Net: 2000},
		{Name: "D", Net: -4000},
		{Name: "E", Net: 4000},
	}

	transfers := ComputeSettlement(balances)
	if len(transfers) != 3 {
		t.Fatalf("expected optimal 3 transfers, got %d: %+v", len(transfers), transfers)
	}
	checkBalancesAfterTransfers(t, balances, transfers)
}

func TestEqualSplitRemainderAndCustomValidation(t *testing.T) {
	trip := SeedTrip()

	// ¥1,000 split equally across 3 members -> 334, 333, 333 (exact sum = 1,000)
	exp := Expense{
		Description:  "Taxi",
		Amount:       1000,
		Category:     "Transit",
		Payer:        "Ken",
		SplitMode:    SplitEqual,
		Participants: []string{"Ken", "Yuki", "Maya"},
	}
	shares := ExpenseShares(exp, trip.Participants)
	if shares["Ken"] != 334 || shares["Yuki"] != 333 || shares["Maya"] != 333 {
		t.Fatalf("unexpected remainder split: %+v", shares)
	}
	var sum int64
	for _, v := range shares {
		sum += v
	}
	if sum != 1000 {
		t.Fatalf("expected share sum 1000, got %d", sum)
	}

	// Custom split short by 500 must fail validation
	badCustom := Expense{
		Description: "Sweets",
		Amount:      2000,
		Category:    "Food",
		Payer:       "Ken",
		SplitMode:   SplitCustom,
		CustomShares: map[string]int64{
			"Ken":  1000,
			"Yuki": 500,
		},
	}
	if err := trip.ValidateExpense(badCustom); err == nil {
		t.Fatalf("expected validation error for short custom shares")
	}

	// Custom split matching total passes validation
	goodCustom := badCustom
	goodCustom.CustomShares["Maya"] = 500
	if err := trip.ValidateExpense(goodCustom); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestParticipantsValidationAndRemovalGuard(t *testing.T) {
	trip := SeedTrip()

	if err := trip.AddParticipant("   "); err == nil {
		t.Fatalf("expected error for blank participant")
	}
	if err := trip.AddParticipant("ken"); err == nil {
		t.Fatalf("expected case-insensitive duplicate error for 'ken'")
	}
	if err := trip.AddParticipant("Hana"); err != nil {
		t.Fatalf("failed adding Hana: %v", err)
	}
	if !trip.CanRemoveParticipant("Hana") {
		t.Fatalf("expected Hana to be removable (no expenses)")
	}
	if trip.CanRemoveParticipant("Ken") {
		t.Fatalf("expected Ken NOT to be removable (has expenses)")
	}
	if err := trip.RemoveParticipant("Ken"); err == nil {
		t.Fatalf("expected error removing participant with expenses")
	}
	if err := trip.RemoveParticipant("Hana"); err != nil {
		t.Fatalf("expected removing Hana to succeed: %v", err)
	}
}

func TestStorePersistenceAndReset(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trip.json")
	store := NewStore(path)

	trip, err := store.LoadOrSeed()
	if err != nil {
		t.Fatalf("LoadOrSeed failed: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected seed save file to be written: %v", err)
	}

	if err := trip.AddParticipant("Hana"); err != nil {
		t.Fatalf("AddParticipant failed: %v", err)
	}
	if _, err := trip.AddExpense(Expense{
		Description:  "Tea House",
		Amount:       5000,
		Category:     "Food",
		Payer:        "Hana",
		SplitMode:    SplitEqual,
		Participants: []string{"Ken", "Yuki", "Maya", "Alex", "Hana"},
	}); err != nil {
		t.Fatalf("AddExpense failed: %v", err)
	}
	if err := store.Save(trip); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	reloaded, err := store.LoadOrSeed()
	if err != nil {
		t.Fatalf("reload failed: %v", err)
	}
	if len(reloaded.Participants) != 5 || len(reloaded.Expenses) != 7 {
		t.Fatalf("reloaded trip mismatch: %d participants, %d expenses", len(reloaded.Participants), len(reloaded.Expenses))
	}

	resetTrip, err := store.ResetSample()
	if err != nil {
		t.Fatalf("ResetSample failed: %v", err)
	}
	if len(resetTrip.Participants) != 4 || len(resetTrip.Expenses) != 6 {
		t.Fatalf("reset trip mismatch: %d participants, %d expenses", len(resetTrip.Participants), len(resetTrip.Expenses))
	}
}

func TestHeadlessUIAndScreenshots(t *testing.T) {
	a := test.NewTempApp(t)
	w := a.NewWindow("splittrip — Kyoto Weekend")
	w.Resize(fyne.NewSize(1180, 760))

	store := NewStore(filepath.Join(t.TempDir(), "trip.json"))
	ui, err := NewSplitTripUI(a, w, store, false)
	if err != nil {
		t.Fatalf("NewSplitTripUI failed: %v", err)
	}

	// Render light screenshot via Fyne's headless software canvas
	lightImg := w.Canvas().Capture()
	if lightImg == nil || lightImg.Bounds().Dx() < 1000 || lightImg.Bounds().Dy() < 600 {
		t.Fatalf("unexpected light capture dimensions: %v", lightImg)
	}

	// Switch to dark mode and capture dark screenshot
	ui.ToggleTheme()
	if !ui.theme.Dark {
		t.Fatalf("expected dark theme after toggle")
	}
	darkImg := w.Canvas().Capture()
	if darkImg == nil || darkImg.Bounds().Dx() < 1000 || darkImg.Bounds().Dy() < 600 {
		t.Fatalf("unexpected dark capture dimensions: %v", darkImg)
	}

	// Verify light mode is noticeably brighter than dark mode
	lightLuma := averageLuminance(lightImg)
	darkLuma := averageLuminance(darkImg)
	if lightLuma <= darkLuma+40 {
		t.Fatalf("expected light mode (luma=%.1f) to be substantially brighter than dark mode (luma=%.1f)", lightLuma, darkLuma)
	}

	if outDir := os.Getenv("SPLITTRIP_SCREENSHOT_DIR"); outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatalf("mkdir screenshot dir: %v", err)
		}
		if err := savePNG(filepath.Join(outDir, "light.png"), lightImg); err != nil {
			t.Fatalf("save light.png: %v", err)
		}
		if err := savePNG(filepath.Join(outDir, "dark.png"), darkImg); err != nil {
			t.Fatalf("save dark.png: %v", err)
		}
	}

	// Switch back to light and verify interactive state mutations end-to-end
	ui.ToggleTheme()

	// Add & remove unused participant
	if err := ui.AddParticipant("Sora"); err != nil {
		t.Fatalf("AddParticipant(Sora) failed: %v", err)
	}
	if len(ui.trip.Participants) != 5 {
		t.Fatalf("expected 5 participants, got %d", len(ui.trip.Participants))
	}
	if err := ui.RemoveParticipant("Sora"); err != nil {
		t.Fatalf("RemoveParticipant(Sora) failed: %v", err)
	}

	// Add an expense and verify settlement math updates cleanly
	added, err := ui.AddExpense(Expense{
		Description:  "Gion Matcha Parfait",
		Amount:       4000,
		Category:     "Food",
		Payer:        "Alex",
		SplitMode:    SplitEqual,
		Participants: []string{"Ken", "Yuki", "Maya", "Alex"},
		Date:         "Sun",
	})
	if err != nil {
		t.Fatalf("AddExpense failed: %v", err)
	}
	if ui.trip.TotalSpend() != 103600 {
		t.Fatalf("expected total spend 103600, got %d", ui.trip.TotalSpend())
	}
	balances := ComputeBalances(ui.trip)
	transfers := ComputeSettlement(balances)
	checkBalancesAfterTransfers(t, balances, transfers)

	// Filter by category and payer
	ui.categoryFilter = "Food"
	if got := len(ui.FilteredExpenses()); got != 3 {
		t.Fatalf("expected 3 Food expenses after add, got %d", got)
	}
	ui.payerFilter = "Alex"
	if got := len(ui.FilteredExpenses()); got != 1 {
		t.Fatalf("expected 1 Food expense paid by Alex, got %d", got)
	}

	// Copy settlement summary to clipboard
	summary := ui.CopySettlementSummary()
	clip := a.Clipboard().Content()
	if clip != summary {
		t.Fatalf("clipboard content mismatch")
	}
	if !strings.Contains(clip, "Kyoto Weekend") || !strings.Contains(clip, "Settlement Plan:") {
		t.Fatalf("unexpected settlement summary:\n%s", clip)
	}
	if !ui.copiedFeedback {
		t.Fatalf("expected copiedFeedback to be true immediately after copy")
	}

	// Delete the added expense and reset sample
	ui.DeleteExpense(added.ID)
	if ui.trip.TotalSpend() != 99600 {
		t.Fatalf("expected total spend back to 99600 after delete, got %d", ui.trip.TotalSpend())
	}

	// Verify Add/Edit expense modal renders cleanly without panics
	ui.showExpenseDialog(nil)
	if modalImg := w.Canvas().Capture(); modalImg == nil {
		t.Fatalf("expected non-nil capture with Add Expense modal open")
	}
	firstExp := ui.trip.Expenses[0]
	ui.showExpenseDialog(&firstExp)
	if editImg := w.Canvas().Capture(); editImg == nil {
		t.Fatalf("expected non-nil capture with Edit Expense modal open")
	}
}

func checkBalancesAfterTransfers(t *testing.T, balances []PersonBalance, transfers []Transfer) {
	t.Helper()
	rem := make(map[string]int64, len(balances))
	for _, b := range balances {
		rem[b.Name] = b.Net
	}
	for _, tr := range transfers {
		if tr.Amount <= 0 {
			t.Fatalf("transfer amount must be positive: %+v", tr)
		}
		rem[tr.From] += tr.Amount
		rem[tr.To] -= tr.Amount
	}
	for name, v := range rem {
		if v != 0 {
			t.Fatalf("participant %s still unsettled by %d after transfers %+v", name, v, transfers)
		}
	}
}

func averageLuminance(img image.Image) float64 {
	b := img.Bounds()
	var sum float64
	var count int64
	stepX := max(1, b.Dx()/60)
	stepY := max(1, b.Dy()/60)
	for y := b.Min.Y; y < b.Max.Y; y += stepY {
		for x := b.Min.X; x < b.Max.X; x += stepX {
			r, g, bl, _ := img.At(x, y).RGBA()
			rf := float64(r>>8) * 0.299
			gf := float64(g>>8) * 0.587
			bf := float64(bl>>8) * 0.114
			sum += rf + gf + bf
			count++
		}
	}
	if count == 0 {
		return 0
	}
	return sum / float64(count)
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
