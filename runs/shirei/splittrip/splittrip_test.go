package main

import (
	"path/filepath"
	"strings"
	"testing"

	. "go.hasen.dev/shirei"
)

func TestSeededKyotoBalancesAndSettlement(t *testing.T) {
	trip := SeededKyotoTrip()
	if trip.Name != "Kyoto Weekend" || len(trip.Participants) != 4 || len(trip.Expenses) != 6 {
		t.Fatalf("unexpected seeded trip: name=%q people=%d expenses=%d", trip.Name, len(trip.Participants), len(trip.Expenses))
	}
	if got := trip.TotalSpent(); got != 112200 {
		t.Fatalf("TotalSpent = %d, want 112200", got)
	}

	balances := ComputeBalances(trip)
	wantNet := map[string]int64{
		"Ken":  29400,
		"Yuki": 2600,
		"Maya": -9200,
		"Alex": -22800,
	}
	var sumNet int64
	for _, b := range balances {
		sumNet += b.Net
		if b.Net != wantNet[b.Name] {
			t.Errorf("balance[%s]: net=%d (paid=%d share=%d), want %d", b.Name, b.Net, b.Paid, b.FairShare, wantNet[b.Name])
		}
	}
	if sumNet != 0 {
		t.Fatalf("net balances do not sum to zero: %d", sumNet)
	}

	transfers := ComputeSettlement(balances)
	if len(transfers) != 3 {
		t.Fatalf("got %d transfers (%+v), want 3", len(transfers), transfers)
	}
	// Verify applying transfers zeros every person's balance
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
			t.Errorf("after settlement %s still has balance %d", name, rem)
		}
	}
}

func TestMinimumTransfersZeroSumSubsetCancellation(t *testing.T) {
	// Classic case where naive greedy can take 4 transfers instead of 3:
	// A:+100, B:+50, C:-100, D:-30, E:-20 -> {A,C} cancels in 1 transfer, {B,D,E} in 2 transfers = 3 total.
	balances := []PersonBalance{
		{Name: "A", Net: 100},
		{Name: "B", Net: 50},
		{Name: "C", Net: -100},
		{Name: "D", Net: -30},
		{Name: "E", Net: -20},
	}
	transfers := ComputeSettlement(balances)
	if len(transfers) != 3 {
		t.Fatalf("expected optimal 3 transfers, got %d: %+v", len(transfers), transfers)
	}
}

func TestEqualSplitRemainderConservation(t *testing.T) {
	exp := Expense{
		ID:           "exp-rem",
		Description:  "Coffee",
		Amount:       1000,
		Category:     CategoryFood,
		Payer:        "Ken",
		SplitMode:    SplitEqual,
		Participants: []string{"Ken", "Yuki", "Maya"},
	}
	shares := ExpenseShares(exp)
	var sum int64
	for _, v := range shares {
		sum += v
	}
	if sum != 1000 {
		t.Fatalf("sum of shares = %d, want 1000", sum)
	}
	if shares["Ken"] != 334 || shares["Yuki"] != 333 || shares["Maya"] != 333 {
		t.Fatalf("unexpected remainder distribution: %+v", shares)
	}
}

func TestParticipantsValidationAndRemoval(t *testing.T) {
	st := NewAppState("", false)
	// Empty name rejected
	st.NewParticipantName = "   "
	if st.AddParticipant() {
		t.Fatal("expected empty name to fail")
	}
	// Duplicate name (case-insensitive) rejected
	st.NewParticipantName = "ken"
	if st.AddParticipant() {
		t.Fatal("expected duplicate name to fail")
	}
	// Valid new participant accepted
	st.NewParticipantName = "Hana"
	if !st.AddParticipant() {
		t.Fatalf("expected Hana to be added, got error: %s", st.ParticipantError)
	}
	// Cannot remove participant with expenses
	if st.RemoveParticipant("Ken") {
		t.Fatal("expected Ken (has expenses) not to be removable")
	}
	// Can remove participant without expenses
	if !st.RemoveParticipant("Hana") {
		t.Fatalf("expected Hana (0 expenses) to be removable, err=%s", st.ParticipantError)
	}
}

func TestAddExpenseValidationAndPersistence(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "trip.json")
	st := NewAppState(tmp, false)

	// Invalid custom split remainder
	st.OpenAddExpense()
	st.FormDesc = "Sake tasting"
	st.FormAmount = "4000"
	st.FormCategory = CategoryFood
	st.FormPayer = "Alex"
	st.FormSplitMode = SplitCustom
	*st.ensureCustomBuf("Alex") = "1500"
	*st.ensureCustomBuf("Ken") = "1500"
	if st.SubmitExpenseForm() {
		t.Fatal("expected custom split short by 1000 to be rejected")
	}
	if !strings.Contains(st.FormError, "short by ¥1,000") {
		t.Fatalf("unexpected error: %q", st.FormError)
	}

	// Fix custom shares to exact total
	*st.ensureCustomBuf("Ken") = "2500"
	if !st.SubmitExpenseForm() {
		t.Fatalf("expected valid custom expense to save, err=%q", st.FormError)
	}

	// Reload from disk and verify persistence
	reloaded, err := LoadOrSeedTrip(tmp)
	if err != nil {
		t.Fatalf("LoadOrSeedTrip failed: %v", err)
	}
	if len(reloaded.Expenses) != 7 {
		t.Fatalf("reloaded expense count = %d, want 7", len(reloaded.Expenses))
	}
	if reloaded.Expenses[0].Description != "Sake tasting" || reloaded.Expenses[0].Amount != 4000 {
		t.Fatalf("unexpected persisted expense: %+v", reloaded.Expenses[0])
	}

	// Verify settlement summary formatting
	summary := st.CopySettlementSummary()
	if !strings.Contains(summary, "Kyoto Weekend") || !strings.Contains(summary, "Minimum Transfers:") {
		t.Fatalf("unexpected summary:\n%s", summary)
	}
}

func TestHeadlessRenderAndInteractiveFlow(t *testing.T) {
	st := NewAppState("", false)

	// Render both light and dark headless images cleanly
	lightImg := RenderToImage(1160, 760, st.RootView)
	if lightImg == nil || lightImg.Bounds().Dx() == 0 || lightImg.Bounds().Dy() == 0 {
		t.Fatal("light headless render produced empty image")
	}
	st.SetDarkModeState(true)
	darkImg := RenderToImage(1160, 760, st.RootView)
	if darkImg == nil || darkImg.Bounds().Dx() == 0 || darkImg.Bounds().Dy() == 0 {
		t.Fatal("dark headless render produced empty image")
	}

	// Drive headless frames to click Add Expense button and verify modal opens
	st.SetDarkModeState(false)
	stepFrame := func(mouse Vec2, action MouseAction) {
		GetHost().WindowSize = Vec2{1160, 760}
		GetInputState().MousePoint = mouse
		GetFrameInput().Mouse = action
		GetFrameInput().Scroll = Vec2{}
		GetFrameInput().Motion = Vec2{}
		GetFrameInput().Key = 0
		GetFrameInput().Text = ""
		RunFrameFn(func() {
			ModAttrs(func(a *AttrSet) { a.Animations = 0 })
			st.RootView()
		})
	}

	stepFrame(Vec2{-1000, -1000}, 0) // settle geometry
	btn, ok := QueryContainer("add-expense-btn")
	if !ok {
		t.Fatal("add-expense-btn not found in access tree")
	}
	center := Vec2Add(btn.Rect.Origin, Vec2{btn.Rect.Size[0] / 2, btn.Rect.Size[1] / 2})
	stepFrame(center, MouseClick)
	stepFrame(center, MouseRelease)
	if !st.ModalOpen {
		t.Fatal("expected clicking add-expense-btn to open the expense modal")
	}

	// Click theme toggle after closing modal
	st.CloseModal()
	stepFrame(Vec2{-1000, -1000}, 0)
	themeBtn, ok := QueryContainer("toggle-theme-btn")
	if !ok {
		t.Fatal("toggle-theme-btn not found")
	}
	tCenter := Vec2Add(themeBtn.Rect.Origin, Vec2{themeBtn.Rect.Size[0] / 2, themeBtn.Rect.Size[1] / 2})
	stepFrame(tCenter, MouseClick)
	stepFrame(tCenter, MouseRelease)
	if !st.DarkMode {
		t.Fatal("expected clicking toggle-theme-btn to enable dark mode")
	}
}
