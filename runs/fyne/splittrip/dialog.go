package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

const (
	modeLabelEqual  = "Equal split"
	modeLabelCustom = "Custom amounts"
)

// showExpenseDialog opens a modal dialog to add a new expense or edit an existing one.
func (u *SplitTripUI) showExpenseDialog(existing *Expense) {
	if len(u.trip.Participants) == 0 {
		dialog.ShowInformation("No Travelers", "Add at least one participant before recording an expense.", u.win)
		return
	}

	p := u.theme.Palette()
	isEdit := existing != nil
	title := "Add Expense"
	confirmLabel := "Add Expense"
	if isEdit {
		title = "Edit Expense"
		confirmLabel = "Save Changes"
	}

	descEntry := widget.NewEntry()
	descEntry.SetPlaceHolder("e.g. Matcha desserts in Gion")

	amountEntry := widget.NewEntry()
	amountEntry.SetPlaceHolder("e.g. 6400")
	amountEntry.TextStyle = fyne.TextStyle{Monospace: true}

	catSelect := widget.NewSelect(Categories, nil)
	catSelect.SetSelected("Food")

	payerSelect := widget.NewSelect(slices.Clone(u.trip.Participants), nil)
	payerSelect.SetSelected(u.trip.Participants[0])

	dateEntry := widget.NewEntry()
	dateEntry.SetPlaceHolder("e.g. Sat or Sun")
	dateEntry.SetText("Sun")

	if isEdit {
		descEntry.SetText(existing.Description)
		amountEntry.SetText(strconv.FormatInt(existing.Amount, 10))
		catSelect.SetSelected(existing.Category)
		if slices.Contains(u.trip.Participants, existing.Payer) {
			payerSelect.SetSelected(existing.Payer)
		}
		if existing.Date != "" {
			dateEntry.SetText(existing.Date)
		}
	}

	// Split mode state
	equalChecks := make(map[string]*widget.Check, len(u.trip.Participants))
	equalBox := container.New(layout.NewGridLayoutWithColumns(2))
	equalStatus := canvas.NewText("", p.TextSecondary)
	equalStatus.TextSize = 12
	equalStatus.TextStyle = fyne.TextStyle{Monospace: true}

	customEntries := make(map[string]*widget.Entry, len(u.trip.Participants))
	customBox := container.New(layout.NewCustomPaddedVBoxLayout(6))
	customRemainder := canvas.NewText("", p.TextSecondary)
	customRemainder.TextSize = 12
	customRemainder.TextStyle = fyne.TextStyle{Bold: true, Monospace: true}

	errorText := canvas.NewText("", p.Negative)
	errorText.TextSize = 12
	errorText.TextStyle = fyne.TextStyle{Bold: true}
	errorText.Hide()

	var updateLivePreview func()

	for _, member := range u.trip.Participants {
		m := member
		checked := true
		if isEdit {
			if existing.SplitMode == SplitEqual {
				checked = slices.Contains(existing.Participants, m)
			} else {
				checked = existing.CustomShares[m] > 0
			}
		}
		chk := widget.NewCheck(m, func(_ bool) {
			if updateLivePreview != nil {
				updateLivePreview()
			}
		})
		chk.Checked = checked
		equalChecks[m] = chk
		equalBox.Add(chk)

		ent := widget.NewEntry()
		ent.SetPlaceHolder("0")
		ent.TextStyle = fyne.TextStyle{Monospace: true}
		if isEdit && existing.SplitMode == SplitCustom {
			if v, ok := existing.CustomShares[m]; ok && v > 0 {
				ent.SetText(strconv.FormatInt(v, 10))
			}
		}
		ent.OnChanged = func(_ string) {
			if updateLivePreview != nil {
				updateLivePreview()
			}
		}
		customEntries[m] = ent

		nameLbl := newStyledText(m, p.TextPrimary, 13, false, false)
		yenLbl := newStyledText("¥", p.TextMuted, 13, false, true)
		row := container.NewBorder(nil, nil,
			newMinSizeWrap(fyne.NewSize(110, 0), container.NewCenter(container.NewBorder(nil, nil, nameLbl, nil))),
			nil,
			container.NewBorder(nil, nil, yenLbl, nil, ent),
		)
		customBox.Add(row)
	}

	fillEvenBtn := widget.NewButton("Distribute Evenly", func() {
		total, err := ParseJPY(amountEntry.Text)
		if err != nil || total <= 0 {
			return
		}
		temp := Expense{
			Amount:       total,
			SplitMode:    SplitEqual,
			Participants: slices.Clone(u.trip.Participants),
		}
		shares := ExpenseShares(temp, u.trip.Participants)
		for _, m := range u.trip.Participants {
			customEntries[m].SetText(strconv.FormatInt(shares[m], 10))
		}
		updateLivePreview()
	})
	fillEvenBtn.Importance = widget.LowImportance

	equalPanel := container.New(layout.NewCustomPaddedVBoxLayout(6),
		equalBox,
		equalStatus,
	)
	customPanel := container.New(layout.NewCustomPaddedVBoxLayout(6),
		container.NewBorder(nil, nil, newStyledText("Enter exact ¥ share per traveler:", p.TextSecondary, 12, false, false), fillEvenBtn),
		customBox,
		customRemainder,
	)

	modeArea := container.NewStack(equalPanel, customPanel)
	currentMode := SplitEqual
	if isEdit && existing.SplitMode == SplitCustom {
		currentMode = SplitCustom
	}

	syncModeVisibility := func() {
		if currentMode == SplitEqual {
			equalPanel.Show()
			customPanel.Hide()
		} else {
			equalPanel.Hide()
			customPanel.Show()
		}
		updateLivePreview()
	}

	updateLivePreview = func() {
		total, err := ParseJPY(amountEntry.Text)
		if currentMode == SplitEqual {
			selected := 0
			for _, m := range u.trip.Participants {
				if equalChecks[m].Checked {
					selected++
				}
			}
			if selected == 0 {
				equalStatus.Text = "Select at least 1 participant"
				equalStatus.Color = p.Negative
			} else if err != nil || total <= 0 {
				equalStatus.Text = fmt.Sprintf("Splitting equally across %d members", selected)
				equalStatus.Color = p.TextSecondary
			} else {
				base := total / int64(selected)
				rem := total % int64(selected)
				if rem == 0 {
					equalStatus.Text = fmt.Sprintf("%s / person across %d members", FormatJPY(base), selected)
				} else {
					equalStatus.Text = fmt.Sprintf("~%s / person across %d members (+¥1 on first %d)", FormatJPY(base), selected, rem)
				}
				equalStatus.Color = p.Positive
			}
			equalStatus.Refresh()
			return
		}

		// Custom mode live remainder check
		var assigned int64
		hasInvalid := false
		for _, m := range u.trip.Participants {
			raw := strings.TrimSpace(customEntries[m].Text)
			if raw == "" {
				continue
			}
			v, perr := ParseJPY(raw)
			if perr != nil || v < 0 {
				hasInvalid = true
				continue
			}
			assigned += v
		}
		if hasInvalid {
			customRemainder.Text = "Enter non-negative whole numbers for each share"
			customRemainder.Color = p.Negative
		} else if err != nil || total <= 0 {
			customRemainder.Text = fmt.Sprintf("Assigned: %s (enter expense total above)", FormatJPY(assigned))
			customRemainder.Color = p.TextSecondary
		} else {
			diff := total - assigned
			switch {
			case diff == 0:
				customRemainder.Text = fmt.Sprintf("Assigned %s / %s — Balanced ✓", FormatJPY(assigned), FormatJPY(total))
				customRemainder.Color = p.Positive
			case diff > 0:
				customRemainder.Text = fmt.Sprintf("Assigned %s / %s — Remaining %s", FormatJPY(assigned), FormatJPY(total), FormatJPY(diff))
				customRemainder.Color = p.Warning
			default:
				customRemainder.Text = fmt.Sprintf("Assigned %s / %s — Over by %s", FormatJPY(assigned), FormatJPY(total), FormatJPY(-diff))
				customRemainder.Color = p.Negative
			}
		}
		customRemainder.Refresh()
	}

	amountEntry.OnChanged = func(_ string) {
		updateLivePreview()
	}

	modeRadio := widget.NewRadioGroup([]string{modeLabelEqual, modeLabelCustom}, func(sel string) {
		if sel == modeLabelCustom {
			currentMode = SplitCustom
		} else {
			currentMode = SplitEqual
		}
		syncModeVisibility()
	})
	modeRadio.Horizontal = true
	if currentMode == SplitCustom {
		modeRadio.SetSelected(modeLabelCustom)
	} else {
		modeRadio.SetSelected(modeLabelEqual)
	}
	syncModeVisibility()

	var dlg *dialog.CustomDialog

	showError := func(msg string) {
		errorText.Text = msg
		errorText.Show()
		errorText.Refresh()
	}

	saveBtn := widget.NewButton(confirmLabel, func() {
		amount, err := ParseJPY(amountEntry.Text)
		if err != nil {
			showError(err.Error())
			return
		}
		exp := Expense{
			Description: strings.TrimSpace(descEntry.Text),
			Amount:      amount,
			Category:    catSelect.Selected,
			Payer:       payerSelect.Selected,
			SplitMode:   currentMode,
			Date:        strings.TrimSpace(dateEntry.Text),
		}
		if isEdit {
			exp.ID = existing.ID
		}

		if currentMode == SplitEqual {
			for _, m := range u.trip.Participants {
				if equalChecks[m].Checked {
					exp.Participants = append(exp.Participants, m)
				}
			}
		} else {
			exp.CustomShares = make(map[string]int64, len(u.trip.Participants))
			for _, m := range u.trip.Participants {
				raw := strings.TrimSpace(customEntries[m].Text)
				if raw == "" {
					continue
				}
				v, perr := ParseJPY(raw)
				if perr != nil {
					showError(fmt.Sprintf("%s's share must be a whole number", m))
					return
				}
				if v < 0 {
					showError(fmt.Sprintf("%s's share cannot be negative", m))
					return
				}
				if v > 0 {
					exp.CustomShares[m] = v
				}
			}
		}

		var saveErr error
		if isEdit {
			saveErr = u.UpdateExpense(exp)
		} else {
			_, saveErr = u.AddExpense(exp)
		}
		if saveErr != nil {
			showError(saveErr.Error())
			return
		}
		dlg.Hide()
	})
	saveBtn.Importance = widget.HighImportance

	cancelBtn := widget.NewButton("Cancel", func() {
		dlg.Hide()
	})

	fieldLabel := func(s string) fyne.CanvasObject {
		return newStyledText(s, p.TextSecondary, 12, true, false)
	}

	topGrid := container.New(layout.NewGridLayoutWithColumns(2),
		container.New(layout.NewCustomPaddedVBoxLayout(4), fieldLabel("Amount (JPY ¥)"), amountEntry),
		container.New(layout.NewCustomPaddedVBoxLayout(4), fieldLabel("Day / Label"), dateEntry),
	)
	selectGrid := container.New(layout.NewGridLayoutWithColumns(2),
		container.New(layout.NewCustomPaddedVBoxLayout(4), fieldLabel("Category"), catSelect),
		container.New(layout.NewCustomPaddedVBoxLayout(4), fieldLabel("Paid by"), payerSelect),
	)

	formBody := container.New(layout.NewCustomPaddedVBoxLayout(10),
		container.New(layout.NewCustomPaddedVBoxLayout(4), fieldLabel("Description"), descEntry),
		topGrid,
		selectGrid,
		newHairline(p.Divider),
		container.New(layout.NewCustomPaddedVBoxLayout(4), fieldLabel("Split Mode"), modeRadio),
		modeArea,
		errorText,
		newHairline(p.Divider),
		container.NewHBox(layout.NewSpacer(), cancelBtn, saveBtn),
	)

	wrapped := newMinSizeWrap(fyne.NewSize(460, 0), container.New(layout.NewCustomPaddedLayout(6, 4, 8, 8), formBody))
	dlg = dialog.NewCustomWithoutButtons(title, wrapped, u.win)
	dlg.Show()
}
