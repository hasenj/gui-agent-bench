package main

import (
	"flag"
	"fmt"
	"os"

	app "go.hasen.dev/shirei/app"

	. "go.hasen.dev/shirei"
)

func main() {
	pngPath := flag.String("png", "", "render one settled headless frame to PNG and exit")
	darkFlag := flag.Bool("dark", false, "start in dark mode")
	dataPath := flag.String("data", "", "path to JSON save file (default: user config dir)")
	width := flag.Int("width", 1200, "window / snapshot width in logical points")
	height := flag.Int("height", 780, "window / snapshot height in logical points")
	flag.Parse()

	resolvedData := *dataPath
	if resolvedData == "" && *pngPath == "" {
		resolvedData = DefaultDataPath()
	}

	state := NewAppState(resolvedData, *darkFlag)

	if *pngPath != "" {
		if err := RenderToPNG(*pngPath, *width, *height, state.RootView); err != nil {
			fmt.Fprintf(os.Stderr, "render png failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	app.SetupWindow("SplitTrip — Kyoto Weekend", *width, *height)
	app.Run(state.RootView)
}
