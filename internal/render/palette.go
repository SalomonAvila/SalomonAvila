package render

import (
	"fmt"
	"html"
	"strings"
)

// Theme defines a complete color palette for dark or light mode SVGs.
type Theme struct {
	Name        string
	Canvas      string
	Surface     string
	SurfaceAlt  string
	Border      string
	BorderSub   string
	Text        string
	TextMuted   string
	TextDim     string
	Accent      string
	Green       string
	Amber       string
	Red         string
	Cyan        string
	Purple      string
	PlinthTop   string
	PlinthLeft  string
	PlinthRight string
	// 5 contribution levels (0..4), each with [top, left, right] face shades.
	IsoShades [5][3]string
}

var DarkTheme = Theme{
	Name:        "dark",
	Canvas:      "#0d1117",
	Surface:     "#161b22",
	SurfaceAlt:  "#1c2128",
	Border:      "#30363d",
	BorderSub:   "#21262d",
	Text:        "#e6edf3",
	TextMuted:   "#8b949e",
	TextDim:     "#6e7681",
	Accent:      "#58a6ff",
	Green:       "#3fb950",
	Amber:       "#d29922",
	Red:         "#f85149",
	Cyan:        "#39c5cf",
	Purple:      "#a371f7",
	PlinthTop:   "#161b22",
	PlinthLeft:  "#0f141a",
	PlinthRight: "#0a0e13",
	IsoShades: [5][3]string{
		{"#1e252e", "#171d24", "#11161c"}, // level 0
		{"#1f5c35", "#164627", "#0f331c"}, // level 1
		{"#268443", "#1c6733", "#144d26"}, // level 2
		{"#34b553", "#269240", "#1b6f30"}, // level 3
		{"#56e373", "#39c257", "#269941"}, // level 4
	},
}

var LightTheme = Theme{
	Name:        "light",
	Canvas:      "#ffffff",
	Surface:     "#f6f8fa",
	SurfaceAlt:  "#eef2f6",
	Border:      "#d0d7de",
	BorderSub:   "#e5e9ef",
	Text:        "#1f2328",
	TextMuted:   "#57606a",
	TextDim:     "#6e7781",
	Accent:      "#0969da",
	Green:       "#1a7f37",
	Amber:       "#9a6700",
	Red:         "#cf222e",
	Cyan:        "#0a7c86",
	Purple:      "#8250df",
	PlinthTop:   "#f0f3f6",
	PlinthLeft:  "#dde3ea",
	PlinthRight: "#cbd4de",
	IsoShades: [5][3]string{
		{"#e7ecf0", "#d4dce4", "#c2ccd6"}, // level 0
		{"#9be9a8", "#79d38a", "#5cb96f"}, // level 1
		{"#40c463", "#2da44e", "#20843c"}, // level 2
		{"#30a14e", "#22823d", "#18642e"}, // level 3
		{"#216e39", "#17532a", "#0f3b1e"}, // level 4
	},
}

const (
	monoFont = "'JetBrains Mono','Fira Code','SFMono-Regular',ui-monospace,Menlo,Consolas,monospace"
	sansFont = "-apple-system,BlinkMacSystemFont,'Segoe UI',Helvetica,Arial,sans-serif"
)

func esc(s string) string {
	return html.EscapeString(s)
}

func formatInt(n int) string {
	s := fmt.Sprintf("%d", n)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	rem := len(s) % 3
	if rem > 0 {
		out = append(out, s[:rem]...)
	}
	for i := rem; i < len(s); i += 3 {
		if len(out) > 0 {
			out = append(out, ',')
		}
		out = append(out, s[i:i+3]...)
	}
	return string(out)
}

func truncateText(s string, max int) string {
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max-1]) + "…"
}
