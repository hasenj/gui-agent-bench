package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSeededKyotoWeekendTrip(t *testing.T) {
	trip := DefaultTrip()
	if trip.Name != "Kyoto Weekend" || trip.Currency != "JPY" {
		t.Fatalf("unexpected trip metadata: %+v", trip)
	}
	if len(trip.Participants) != 4 {
		t.Fatalf("expected 4 participants, got %d", len(trip.Participants))
	}
	if len(trip.Expenses) != 6 {
		t.Fatalf("expected 6 expenses, got %d", len(trip.Expenses))
	}
	if got := TotalSpend(trip); got != 144800 {
		t.Fatalf("expected total spend 144800, got %d", got)
	}

	bals := ComputeBalances(trip)
	expected := map[string][3]int64{
		"Ken":  {64800, 34800, 30000},
		"Yuki": {55200, 36800, 18400},
		"Maya": {18400, 37000, -18600},
		"Alex": {6400, 36200, -29800},
	}
	var netSum int64
	for _, b := range bals {
		netSum += b.Net
		want, ok := expected[b.Name]
		if !ok {
			t.Fatalf("unexpected participant %q", b.Name)
		}
		if b.Paid != want[0] || b.FairShare != want[1] || b.Net != want[2] {
			t.Errorf("%s: got Paid=%d Share=%d Net=%d, want %v", b.Name, b.Paid, b.FairShare, b.Net, want)
		}
	}
	if netSum != 0 {
		t.Fatalf("net balances must sum to 0, got %d", netSum)
	}

	transfers := ComputeSettlements(bals)
	if len(transfers) != 3 {
		t.Fatalf("expected 3 transfers, got %d: %+v", len(transfers), transfers)
	}
	verifyTransfersSettle(t, bals, transfers)
}

func TestOptimalMinimumTransfers(t *testing.T) {
	// Classic case where greedy largest-with-largest takes 5 transfers,
	// while exact zero-sum subset partition finds 4 transfers:
	// {A:+10000, C:-5000, D:-5000} (2) + {B:+6000, E:-3000, F:-3000} (2).
	bals := []Balance{
		{Name: "A", Net: 10000},
		{Name: "B", Net: 6000},
		{Name: "C", Net: -5000},
		{Name: "D", Net: -5000},
		{Name: "E", Net: -3000},
		{Name: "F", Net: -3000},
	}
	transfers := ComputeSettlements(bals)
	if len(transfers) != 4 {
		t.Fatalf("expected optimal 4 transfers, got %d: %+v", len(transfers), transfers)
	}
	verifyTransfersSettle(t, bals, transfers)

	// Settled-up case
	settled := []Balance{{Name: "Ken", Net: 0}, {Name: "Yuki", Net: 0}}
	if tr := ComputeSettlements(settled); len(tr) != 0 {
		t.Fatalf("expected 0 transfers when settled, got %+v", tr)
	}
}

func verifyTransfersSettle(t *testing.T, bals []Balance, transfers []Transfer) {
	t.Helper()
	net := make(map[string]int64, len(bals))
	for _, b := range bals {
		net[b.Name] = b.Net
	}
	for _, tr := range transfers {
		if tr.Amount <= 0 {
			t.Fatalf("transfer must be positive: %+v", tr)
		}
		net[tr.From] += tr.Amount
		net[tr.To] -= tr.Amount
	}
	for name, v := range net {
		if v != 0 {
			t.Errorf("after transfers, %s still has non-zero balance %d", name, v)
		}
	}
}

func TestEqualSplitRemainderAndCustomValidation(t *testing.T) {
	participants := []string{"Ken", "Yuki", "Maya"}
	exp := Expense{
		Description: "Taxi",
		Amount:      100,
		Category:    "Transit",
		Payer:       "Ken",
		SplitMode:   SplitEqual,
		SplitAmong:  participants,
	}
	shares := ComputeExpenseShares(exp, participants)
	if shares["Ken"] != 34 || shares["Yuki"] != 33 || shares["Maya"] != 33 {
		t.Fatalf("unexpected remainder distribution: %+v", shares)
	}

	// Custom split short by 200
	badCustom := Expense{
		Description: "Snacks",
		Amount:      1000,
		Category:    "Food",
		Payer:       "Ken",
		SplitMode:   SplitCustom,
		CustomSplit: map[string]int64{"Ken": 500, "Yuki": 300},
	}
	if err := ValidateExpense(badCustom, participants); err == nil || !strings.Contains(err.Error(), "short by ¥200") {
		t.Fatalf("expected short-by-200 error, got %v", err)
	}

	// Valid custom split
	badCustom.CustomSplit["Maya"] = 200
	if err := ValidateExpense(badCustom, participants); err != nil {
		t.Fatalf("expected valid custom split, got %v", err)
	}
}

func TestParticipantsCRUDAndPersistence(t *testing.T) {
	trip := DefaultTrip()
	if _, err := AddParticipant(trip, "   "); err == nil {
		t.Fatal("expected error for blank name")
	}
	if _, err := AddParticipant(trip, "ken"); err == nil {
		t.Fatal("expected duplicate error (case-insensitive)")
	}
	trip, err := AddParticipant(trip, "Hana")
	if err != nil {
		t.Fatalf("unexpected error adding Hana: %v", err)
	}
	if _, err := RemoveParticipant(trip, "Ken"); err == nil {
		t.Fatal("expected error removing participant with expenses")
	}
	trip, err = RemoveParticipant(trip, "Hana")
	if err != nil {
		t.Fatalf("expected removing unused Hana to succeed, got %v", err)
	}

	// Persistence round-trip
	path := filepath.Join(t.TempDir(), "trip.json")
	if _, loaded, err := LoadTrip(path); err != nil || loaded {
		t.Fatalf("expected non-existent load to return default without error, loaded=%v err=%v", loaded, err)
	}
	if err := SaveTrip(path, trip); err != nil {
		t.Fatalf("SaveTrip failed: %v", err)
	}
	reloaded, loaded, err := LoadTrip(path)
	if err != nil || !loaded {
		t.Fatalf("LoadTrip failed: loaded=%v err=%v", loaded, err)
	}
	if TotalSpend(reloaded) != TotalSpend(trip) || len(reloaded.Expenses) != len(trip.Expenses) {
		t.Fatalf("reloaded trip mismatch: got %+v", reloaded)
	}

	summary := FormatSettlementSummary(reloaded)
	if !strings.Contains(summary, "Kyoto Weekend") || !strings.Contains(summary, "¥144,800") || !strings.Contains(summary, "→") {
		t.Fatalf("unexpected summary:\n%s", summary)
	}
}

func TestUIAddExpenseAndSettlementMath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trip.json")
	app := NewAppState(path, false)

	tt := ui.NewTester(app.BuildView, 1180, 780)
	t.Cleanup(tt.Close)

	if !tt.HasText("Kyoto Weekend") || !tt.HasText("¥144,800") {
		t.Fatalf("initial seeded view missing expected texts: %q", tt.Texts())
	}

	// 1. Open Add Expense modal & verify validation on empty submit
	if err := tt.Click("+ Add Expense"); err != nil {
		t.Fatalf("click + Add Expense: %v", err)
	}
	if err := tt.Click("Save Expense"); err != nil {
		t.Fatalf("click Save Expense: %v", err)
	}
	if !tt.HasText("Enter an amount") {
		t.Fatalf("expected validation error on empty amount, texts: %q", tt.Texts())
	}

	// 2. Add a new Equal-split expense (Uji Matcha, ¥4,000, paid by Ken, split all 4)
	if err := tt.Focus("Expense description"); err != nil {
		t.Fatalf("focus description: %v", err)
	}
	tt.Type("Uji Matcha Cafe")
	if err := tt.Focus("Expense amount"); err != nil {
		t.Fatalf("focus amount: %v", err)
	}
	tt.Type("4000")
	if err := tt.Click("Save Expense"); err != nil {
		t.Fatalf("submit equal expense: %v", err)
	}

	if !tt.HasText("Uji Matcha Cafe") || !tt.HasText("¥148,800") {
		t.Fatalf("expected new expense and updated total ¥148,800, texts: %q", tt.Texts())
	}
	verifyTransfersSettle(t, ComputeBalances(app.trip.Peek()), ComputeSettlements(ComputeBalances(app.trip.Peek())))

	// 3. Add a Custom-split expense and check live remainder indicator
	if err := tt.Click("+ Add Expense"); err != nil {
		t.Fatalf("reopen modal: %v", err)
	}
	if err := tt.Focus("Expense description"); err != nil {
		t.Fatalf("focus desc: %v", err)
	}
	tt.Type("Souvenir Shop")
	if err := tt.Focus("Expense amount"); err != nil {
		t.Fatalf("focus amount: %v", err)
	}
	tt.Type("3000")
	if err := tt.Click("Custom Amounts"); err != nil {
		t.Fatalf("switch to custom mode: %v", err)
	}
	if !tt.HasText("Remaining: ¥3,000 left to assign") {
		t.Fatalf("expected live remainder of ¥3,000, texts: %q", tt.Texts())
	}
	if err := tt.Focus("Share for Ken"); err != nil {
		t.Fatalf("focus Ken share: %v", err)
	}
	tt.Type("1000")
	if err := tt.Focus("Share for Yuki"); err != nil {
		t.Fatalf("focus Yuki share: %v", err)
	}
	tt.Type("2000")
	if !tt.HasText("Remaining: ¥0") {
		t.Fatalf("expected balanced remainder ¥0, texts: %q", tt.Texts())
	}
	if err := tt.Click("Save Expense"); err != nil {
		t.Fatalf("submit custom expense: %v", err)
	}
	if !tt.HasText("Souvenir Shop") || !tt.HasText("¥151,800") {
		t.Fatalf("expected custom expense and total ¥151,800, texts: %q", tt.Texts())
	}

	// Verify persisted to JSON on disk
	reloaded, loaded, err := LoadTrip(path)
	if err != nil || !loaded || TotalSpend(reloaded) != 151800 {
		t.Fatalf("expected persisted total 151800, got %d (loaded=%v err=%v)", TotalSpend(reloaded), loaded, err)
	}

	assertCleanReactiveGraph(t, tt)
}

func TestUIParticipantsCopyThemeAndReset(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trip.json")
	app := NewAppState(path, false)

	tt := ui.NewTester(app.BuildView, 1180, 780)
	t.Cleanup(tt.Close)

	// Add participant Hana, verify duplicate rejection, then remove Hana
	if err := tt.Focus("New participant name"); err != nil {
		t.Fatalf("focus participant input: %v", err)
	}
	tt.Type("Hana")
	if err := tt.Click("Add participant"); err != nil {
		t.Fatalf("click Add participant: %v", err)
	}
	if !tt.HasText("Hana") || !tt.HasText("5 people") {
		t.Fatalf("expected Hana added, texts: %q", tt.Texts())
	}
	if err := tt.Focus("New participant name"); err != nil {
		t.Fatalf("refocus participant input: %v", err)
	}
	tt.Type("hana")
	if err := tt.Click("Add participant"); err != nil {
		t.Fatalf("click Add duplicate: %v", err)
	}
	if !tt.HasText("already in the trip") {
		t.Fatalf("expected duplicate participant warning, texts: %q", tt.Texts())
	}
	if err := tt.Click("Remove Hana"); err != nil {
		t.Fatalf("click Remove Hana: %v", err)
	}
	if !tt.HasText("4 people") {
		t.Fatalf("expected back to 4 people after removing Hana")
	}

	// Copy settlement summary to clipboard
	if err := tt.Click("Copy Settlement Summary"); err != nil {
		t.Fatalf("click Copy Settlement Summary: %v", err)
	}
	clip := tt.Clipboard()
	if !strings.Contains(clip, "Kyoto Weekend — Settlement Summary") || !strings.Contains(clip, "Alex → Ken: ¥29,800") {
		t.Fatalf("unexpected clipboard content:\n%s", clip)
	}
	if !tt.HasText("Copied!") {
		t.Fatalf("expected visual copy confirmation")
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("Copy Summary") {
		t.Fatalf("expected copy button to reset after timeout")
	}

	// Toggle theme light -> dark -> light
	if err := tt.Click("Toggle theme"); err != nil {
		t.Fatalf("toggle dark: %v", err)
	}
	if !app.dark.Peek() || !tt.HasText("Light") {
		t.Fatalf("expected dark mode active")
	}
	if err := tt.Click("Toggle theme"); err != nil {
		t.Fatalf("toggle light: %v", err)
	}
	if app.dark.Peek() || !tt.HasText("Dark") {
		t.Fatalf("expected light mode active")
	}

	// Edit an existing expense
	if err := tt.Click("Edit Arashiyama Bamboo & Taxi"); err != nil {
		t.Fatalf("click edit expense: %v", err)
	}
	if !tt.HasText("Edit Expense") {
		t.Fatalf("expected Edit Expense dialog open")
	}
	app.formAmount.Set("9000")
	tt.Frame()
	if err := tt.Click("Save Expense"); err != nil {
		t.Fatalf("save edited expense: %v", err)
	}
	if !tt.HasText("¥9,000") || !tt.HasText("¥146,600") {
		t.Fatalf("expected updated amount ¥9,000 and total ¥146,600")
	}

	// Filter by category and payer
	app.filterCategory.Set("Food")
	tt.Frame()
	if !tt.HasText("Showing 2 of 6 items") || tt.HasExactText("Shinkansen Round Trip") {
		t.Fatalf("expected Food filter to show 2 items")
	}
	app.filterPayer.Set("Maya")
	tt.Frame()
	if !tt.HasText("Showing 1 of 6 items") || !tt.HasExactText("Pontocho Izakaya Dinner") {
		t.Fatalf("expected Food + Maya filter to show 1 item")
	}
	app.filterCategory.Set("All")
	app.filterPayer.Set("All")
	tt.Frame()

	// Delete an expense then Reset Sample
	if err := tt.Click("Delete Arashiyama Bamboo & Taxi"); err != nil {
		t.Fatalf("delete expense: %v", err)
	}
	if tt.HasExactText("Arashiyama Bamboo & Taxi") || !tt.HasText("¥137,600") {
		t.Fatalf("expected deleted expense gone and total updated to ¥137,600")
	}
	if err := tt.Click("Reset Sample"); err != nil {
		t.Fatalf("reset sample: %v", err)
	}
	if !tt.HasExactText("Arashiyama Bamboo & Taxi") || !tt.HasText("¥144,800") {
		t.Fatalf("expected reset sample to restore all 6 Kyoto Weekend expenses")
	}

	assertCleanReactiveGraph(t, tt)
}

func TestHeadlessScreenshotRender(t *testing.T) {
	outDir := t.TempDir()
	if os.Getenv("SPLITTRIP_CAPTURE_SCREENSHOTS") == "1" {
		outDir = filepath.Join("..", "..", "..", "screenshots", "mygo", "splittrip")
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatalf("mkdir screenshots dir: %v", err)
		}
	}

	for _, tc := range []struct {
		name string
		dark bool
	}{
		{"light.png", false},
		{"dark.png", true},
	} {
		app := NewAppState("", tc.dark)
		tt := ui.NewTesterWith(app.BuildView, 1180, 780, ui.TesterOptions{Dark: tc.dark})
		tt.SetScale(2)
		tt.Frame()

		img := tt.Image()
		if img == nil || img.Bounds().Dx() == 0 || img.Bounds().Dy() == 0 {
			tt.Close()
			t.Fatalf("rendered empty image for %s", tc.name)
		}

		dst := filepath.Join(outDir, tc.name)
		f, err := os.Create(dst)
		if err != nil {
			tt.Close()
			t.Fatalf("create %s: %v", dst, err)
		}
		if err := png.Encode(f, img); err != nil {
			_ = f.Close()
			tt.Close()
			t.Fatalf("encode %s: %v", dst, err)
		}
		_ = f.Close()
		assertCleanReactiveGraph(t, tt)
		tt.Close()
	}
}

func assertCleanReactiveGraph(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if u := tt.Untracked(); len(u) > 0 {
		t.Errorf("untracked reads: %v", u)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("owned writes: %v", w)
	}
	if se := tt.StaticEffects(); len(se) > 0 {
		t.Errorf("static effects: %v", se)
	}
}
