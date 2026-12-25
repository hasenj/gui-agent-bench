package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	app "go.hasen.dev/shirei/app"

	. "go.hasen.dev/shirei"
	. "go.hasen.dev/shirei/widgets"
)

func resolveInitialCSV(args []string) string {
	if len(args) > 0 && args[0] != "" {
		return args[0]
	}
	candidates := []string{
		filepath.Join("..", "..", "..", "fixtures", "sample_50k.csv"),
		filepath.Join("fixtures", "sample_50k.csv"),
	}
	if exe, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(exeDir, "..", "..", "..", "fixtures", "sample_50k.csv"),
			filepath.Join(exeDir, "fixtures", "sample_50k.csv"),
		)
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	return ""
}

func main() {
	pngOut := flag.String("png", "", "render one settled frame to PATH headlessly and exit")
	dark := flag.Bool("dark", false, "start in dark mode")
	width := flag.Int("width", 1280, "window or snapshot logical width")
	height := flag.Int("height", 800, "window or snapshot logical height")
	quiet := flag.Bool("quiet", false, "open window without activating it")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: csvlens [flags] [file.csv]\n\n")
		fmt.Fprintf(os.Stderr, "Fast local CSV inspector built with Shirei.\n")
		fmt.Fprintf(os.Stderr, "If no file is given, loads ../../../fixtures/sample_50k.csv when present.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	SetLightColorScheme(LightColorScheme())
	SetDarkColorScheme(DarkColorScheme())

	state := NewAppState()
	state.DarkMode = *dark
	SetDarkMode(state.DarkMode)

	if csvPath := resolveInitialCSV(flag.Args()); csvPath != "" {
		if err := state.LoadFile(csvPath); err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not load %s: %v\n", csvPath, err)
		}
	}

	if *pngOut != "" {
		if err := os.MkdirAll(filepath.Dir(*pngOut), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "failed to create output directory: %v\n", err)
			os.Exit(1)
		}
		if err := RenderToPNG(*pngOut, *width, *height, state.RootView); err != nil {
			fmt.Fprintf(os.Stderr, "headless render failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	title := "csvlens"
	if state.Dataset != nil {
		title = fmt.Sprintf("csvlens — %s", filepath.Base(state.Dataset.Path))
	}
	app.SetupWindow(title, *width, *height)
	if *quiet {
		app.SetupQuiet()
	}
	app.SetupDrive()
	app.Run(state.RootView)
}
