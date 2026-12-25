package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestSeedTripBalancesAndSettlements(t *testing.T) {
	trip := SeedTrip()
	if trip.Name != "Kyoto Weekend" {
		t.Fatalf("expected Kyoto Weekend, got %q", trip.Name)
	}
	if len(trip.Participants) != 4 {
		t.Fatalf("expected 4 participants, got %d", len(trip.Participants))
	}
	if len(trip.Expenses) != 6 {
		t.Fatalf("expected 6 expenses, got %d", len(trip.Expenses))
	}
	if got := trip.TotalSpend(); got != 125000 {
		t.Fatalf("expected total spend 125000, got %d", got)
	}

	balances := trip.ComputeBalances()
	var sumPaid, sumShare, sumNet int64
	byName := make(map[string]PersonBalance)
	for _, b := range balances {
		sumPaid += b.Paid
		sumShare += b.FairShare
		sumNet += b.Net
		byName[b.Name] = b
	}
	if sumPaid != 125000 || sumShare != 125000 || sumNet != 0 {
		t.Fatalf("conservation failed: paid=%d share=%d net=%d", sumPaid, sumShare, sumNet)
	}
	if byName["Ken"].Net != 42100 {
		t.Fatalf("expected Ken net +42100, got %d", byName["Ken"].Net)
	}
	if byName["Yuki"].Net != 2600 {
		t.Fatalf("expected Yuki net +2600, got %d", byName["Yuki"].Net)
	}
	if byName["Maya"].Net != -25100 {
		t.Fatalf("expected Maya net -25100, got %d", byName["Maya"].Net)
	}
	if byName["Alex"].Net != -19600 {
		t.Fatalf("expected Alex net -19600, got %d", byName["Alex"].Net)
	}

	transfers := ComputeSettlements(balances)
	if len(transfers) != 3 {
		t.Fatalf("expected 3 transfers, got %d: %+v", len(transfers), transfers)
	}
	verifyTransfersSettle(t, balances, transfers)
}

func TestExactMinimumTransfersSubsetPartition(t *testing.T) {
	// Classic case where greedy largest-to-largest uses 3 transfers,
	// whereas exact subset-sum partitioning finds the optimal 2 transfers:
	//   C -> A: 3000, D -> B: 7000
	balances := []PersonBalance{
		{Name: "A", Net: 3000},
		{Name: "B", Net: 7000},
		{Name: "C", Net: -3000},
		{Name: "D", Net: -7000},
	}
	transfers := ComputeSettlements(balances)
	if len(transfers) != 2 {
		t.Fatalf("expected optimal 2 transfers, got %d: %+v", len(transfers), transfers)
	}
	verifyTransfersSettle(t, balances, transfers)
}

func TestExpenseCrudAndValidation(t *testing.T) {
	trip := SeedTrip()

	// Add equal split expense with non-divisible remainder (1000 / 3 = 334, 333, 333)
	added, err := trip.AddExpense(Expense{
		Description:  "Matcha Ice Cream",
		Amount:       1000,
		Category:     CategoryFood,
		Payer:        "Alex",
		SplitMode:    SplitEqual,
		Participants: []string{"Ken", "Yuki", "Alex"},
	})
	if err != nil {
		t.Fatalf("AddExpense failed: %v", err)
	}
	shares := ExpenseShares(added)
	if shares["Ken"]+shares["Yuki"]+shares["Alex"] != 1000 {
		t.Fatalf("equal remainder split failed: %+v", shares)
	}

	// Custom split validation: mismatched sum should fail
	_, err = trip.AddExpense(Expense{
		Description:  "Bad Split",
		Amount:       5000,
		Category:     CategoryOther,
		Payer:        "Ken",
		SplitMode:    SplitCustom,
		CustomShares: map[string]int64{"Ken": 2000, "Yuki": 2000},
	})
	if err == nil {
		t.Fatal("expected error for mismatched custom shares")
	}

	// Edit expense
	added.Amount = 1500
	added.Description = "Matcha & Wagashi"
	if err := trip.UpdateExpense(added); err != nil {
		t.Fatalf("UpdateExpense failed: %v", err)
	}
	if trip.Expenses[0].Description != "Matcha & Wagashi" || trip.Expenses[0].Amount != 1500 {
		t.Fatalf("expense not updated: %+v", trip.Expenses[0])
	}

	// Delete expense
	if !trip.DeleteExpense(added.ID) {
		t.Fatal("DeleteExpense returned false")
	}
	if len(trip.Expenses) != 6 {
		t.Fatalf("expected 6 expenses after delete, got %d", len(trip.Expenses))
	}
}

func TestParticipantValidationAndRemoval(t *testing.T) {
	trip := SeedTrip()

	if err := trip.AddParticipant("   "); err == nil {
		t.Fatal("expected error for empty participant name")
	}
	if err := trip.AddParticipant("ken"); err == nil {
		t.Fatal("expected error for case-insensitive duplicate")
	}
	if err := trip.RemoveParticipant("Ken"); err == nil {
		t.Fatal("expected error removing participant with expenses")
	}
	if err := trip.AddParticipant("Sora"); err != nil {
		t.Fatalf("AddParticipant failed: %v", err)
	}
	if !trip.CanRemoveParticipant("Sora") {
		t.Fatal("expected Sora to be removable")
	}
	if err := trip.RemoveParticipant("Sora"); err != nil {
		t.Fatalf("RemoveParticipant failed: %v", err)
	}
}

func TestStorageRoundTripAndSummary(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "trip.json")

	// Missing file seeds Kyoto Weekend
	trip, seeded, err := LoadTrip(path)
	if err != nil || !seeded {
		t.Fatalf("expected initial seed, seeded=%v err=%v", seeded, err)
	}
	if err := trip.AddParticipant("Hana"); err != nil {
		t.Fatal(err)
	}
	if err := SaveTrip(path, trip); err != nil {
		t.Fatal(err)
	}

	reloaded, seeded2, err := LoadTrip(path)
	if err != nil || seeded2 {
		t.Fatalf("reload failed: seeded=%v err=%v", seeded2, err)
	}
	if !reloaded.HasParticipant("Hana") {
		t.Fatal("expected persisted participant Hana")
	}

	bals := reloaded.ComputeBalances()
	trs := ComputeSettlements(bals)
	summary := FormatSettlementSummary(&reloaded, bals, trs)
	if !strings.Contains(summary, "Kyoto Weekend") || !strings.Contains(summary, "¥125,000") || !strings.Contains(summary, "Maya -> Ken: ¥25,100") {
		t.Fatalf("unexpected settlement summary:\n%s", summary)
	}
}

func TestHeadlessRenderLightAndDark(t *testing.T) {
	outDir := os.Getenv("SPLITTRIP_SCREENSHOT_DIR")
	size := image.Point{X: 2400, Y: 1560} // 1200x780 @ 2x Retina
	w, err := headless.NewWindow(size.X, size.Y)
	if err != nil {
		t.Fatalf("headless.NewWindow failed: %v", err)
	}
	defer w.Release()

	render := func(dark bool) *image.RGBA {
		a := NewApp("")
		a.trip = SeedTrip()
		a.trip.DarkMode = dark
		a.theme.SetDark(dark)

		var ops op.Ops
		gtx := layout.Context{
			Ops:         &ops,
			Metric:      unit.Metric{PxPerDp: 2, PxPerSp: 2},
			Constraints: layout.Exact(size),
			Now:         time.Now(),
		}
		a.Layout(gtx)
		if err := w.Frame(&ops); err != nil {
			t.Fatalf("headless Frame(dark=%v) failed: %v", dark, err)
		}
		img := image.NewRGBA(image.Rectangle{Max: size})
		if err := w.Screenshot(img); err != nil {
			t.Fatalf("headless Screenshot(dark=%v) failed: %v", dark, err)
		}
		return img
	}

	lightImg := render(false)
	darkImg := render(true)

	// Also verify Add Expense modal renders cleanly in headless mode
	modalApp := NewApp("")
	modalApp.trip = SeedTrip()
	modalApp.openAddModal()
	modalApp.descEd.SetText("Gion Matcha Parfait")
	modalApp.amountEd.SetText("4800")
	var modalOps op.Ops
	modalApp.Layout(layout.Context{
		Ops:         &modalOps,
		Metric:      unit.Metric{PxPerDp: 2, PxPerSp: 2},
		Constraints: layout.Exact(size),
		Now:         time.Now(),
	})
	if err := w.Frame(&modalOps); err != nil {
		t.Fatalf("headless modal Frame failed: %v", err)
	}
	modalImg := image.NewRGBA(image.Rectangle{Max: size})
	if err := w.Screenshot(modalImg); err != nil {
		t.Fatalf("headless modal Screenshot failed: %v", err)
	}
	if imagesEqual(lightImg, modalImg) {
		t.Fatal("modal screenshot identical to light screenshot")
	}

	// Verify both frames rendered non-uniform content and differ between themes
	if isSolidColor(lightImg) {
		t.Fatal("light screenshot is a solid color")
	}
	if isSolidColor(darkImg) {
		t.Fatal("dark screenshot is a solid color")
	}
	if imagesEqual(lightImg, darkImg) {
		t.Fatal("light and dark screenshots are identical")
	}

	if outDir != "" {
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			t.Fatalf("MkdirAll(%q): %v", outDir, err)
		}
		writePNG(t, filepath.Join(outDir, "light.png"), lightImg)
		writePNG(t, filepath.Join(outDir, "dark.png"), darkImg)
	}
}

func verifyTransfersSettle(t *testing.T, balances []PersonBalance, transfers []Transfer) {
	t.Helper()
	net := make(map[string]int64, len(balances))
	for _, b := range balances {
		net[b.Name] = b.Net
	}
	for _, tr := range transfers {
		if tr.Amount <= 0 {
			t.Fatalf("non-positive transfer: %+v", tr)
		}
		net[tr.From] += tr.Amount
		net[tr.To] -= tr.Amount
	}
	for name, rem := range net {
		if rem != 0 {
			t.Fatalf("person %s not settled after transfers, remaining=%d", name, rem)
		}
	}
}

func isSolidColor(img *image.RGBA) bool {
	b := img.Bounds()
	first := img.RGBAAt(b.Min.X, b.Min.Y)
	for y := b.Min.Y; y < b.Max.Y; y += 17 {
		for x := b.Min.X; x < b.Max.X; x += 17 {
			if img.RGBAAt(x, y) != first {
				return false
			}
		}
	}
	return true
}

func imagesEqual(a, b *image.RGBA) bool {
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := 0; i < len(a.Pix); i += 43 {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func writePNG(t *testing.T, path string, img image.Image) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create %s: %v", path, err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatalf("encode %s: %v", path, err)
	}
}
