package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	. "go.hasen.dev/shirei"
	app "go.hasen.dev/shirei/app"
)

func main() {
	pngPath := flag.String("png", "", "render one settled frame to PATH and exit")
	dark := flag.Bool("dark", false, "start in dark mode")
	tab := flag.String("tab", "matches", "initial inspector tab: matches or replace")
	preset := flag.String("preset", "http", "initial preset id: http, iso, email, url, kv")
	width := flag.Int("width", 1280, "window / snapshot logical width")
	height := flag.Int("height", 800, "window / snapshot logical height")
	flag.Parse()

	state := NewAppState()
	state.DarkMode = *dark
	if *preset != "" && *preset != state.PresetID {
		state.LoadPreset(*preset)
	}
	if strings.EqualFold(*tab, "replace") {
		state.ActiveTab = TabReplace
	}
	state.ApplyTheme()

	if *pngPath != "" {
		if err := RenderToPNG(*pngPath, *width, *height, state.View); err != nil {
			fmt.Fprintf(os.Stderr, "render failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	app.SetupWindow("regexlab", *width, *height)
	app.Run(state.View)
}
