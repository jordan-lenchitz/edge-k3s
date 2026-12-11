package main

import (
	"fmt"
	"html/template"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const defaultTagline = "served from a single gcp always-free e2-micro vm (1 gb ram) running k3s, flux gitops, and a zero-port cloudflare tunnel."

var hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type themePalette struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Group       string `json:"group"` // "dark" or "light"
	ColorScheme string `json:"color_scheme"`
	Bg          string `json:"bg"`
	Surface     string `json:"surface"`
	Fg          string `json:"fg"`
	Heading     string `json:"heading"`
	Muted       string `json:"muted"`
	Subtle      string `json:"subtle"`
	BodyList    string `json:"body_list"`
	Link        string `json:"link"`
	Border      string `json:"border"`
	Divider     string `json:"divider"`
	Trace       string `json:"trace"`
}

func (p themePalette) SwatchCSS() template.CSS {
	return template.CSS(fmt.Sprintf("background:%s; box-shadow: inset -9px 0 0 %s;", p.Bg, p.Link))
}

type themeFont struct {
	ID           string `json:"id"`
	Label        string `json:"label"`
	Group        string `json:"group"` // "serif", "sans", "mono"
	Stack        string `json:"stack"`
	GoogleFamily string `json:"google_family,omitempty"`
}

func (f themeFont) FontCSS() template.CSS {
	return template.CSS("font-family:" + f.Stack)
}

type themeAccent struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Color string `json:"color"`
}

func (a themeAccent) SwatchCSS() template.CSS {
	if a.Color == "" {
		return template.CSS("background:linear-gradient(135deg,#79c0ff,#5eead4);")
	}
	return template.CSS("background:" + a.Color + ";")
}

type themeOption struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Value string `json:"value,omitempty"`
}

type themeState struct {
	Palette              string `json:"palette"`
	Font                 string `json:"font"`
	Accent               string `json:"accent"`
	CustomAccent         string `json:"custom_accent,omitempty"`
	Width                string `json:"width"`
	Scale                string `json:"scale"`
	PanelStyle           string `json:"panel_style"`
	Texture              string `json:"texture"`
	HeadingStyle         string `json:"heading_style"`
	LinkStyle            string `json:"link_style"`
	StatusBanner         string `json:"status_banner,omitempty"`
	CustomTagline        string `json:"custom_tagline,omitempty"`
	HideTrace            bool   `json:"hide_trace,omitempty"`
	HideHow              bool   `json:"hide_how,omitempty"`
	HideSelf             bool   `json:"hide_self,omitempty"`
	HideLinks            bool   `json:"hide_links,omitempty"`
	FactorizerEnabled    bool   `json:"factorizer_enabled,omitempty"`
	FactorizerDifficulty string `json:"factorizer_difficulty"`
	FactorizerPlacement  string `json:"factorizer_placement"`
	UpdatedAt            string `json:"updated_at,omitempty"`
	UpdatedBy            string `json:"updated_by,omitempty"`
}

type resolvedTheme struct {
	State          themeState
	ColorScheme    template.CSS
	Bg             template.CSS
	Surface        template.CSS
	Fg             template.CSS
	Heading        template.CSS
	Muted          template.CSS
	Subtle         template.CSS
	BodyList       template.CSS
	Link           template.CSS
	Border         template.CSS
	Divider        template.CSS
	Trace          template.CSS
	FontStack      template.CSS
	GoogleFontsURL template.URL
	MaxWidth       template.CSS
	FontSize       template.CSS
	Tagline        string
}

var (
	palettes = []themePalette{
		// Dark palettes
		{
			ID: "github-dark", Label: "GitHub Dark", Group: "dark", ColorScheme: "dark",
			Bg: "#0d1117", Surface: "#161b22", Fg: "#d0d7de", Heading: "#f0f6fc",
			Muted: "#9aa4b0", Subtle: "#8b949e", BodyList: "#b1bac4", Link: "#79c0ff",
			Border: "#262c36", Divider: "#21262d", Trace: "#e6edf3",
		},
		{
			ID: "nord", Label: "Nord", Group: "dark", ColorScheme: "dark",
			Bg: "#2e3440", Surface: "#3b4252", Fg: "#d8dee9", Heading: "#eceff4",
			Muted: "#a5b1c2", Subtle: "#8899ad", BodyList: "#cfd6e2", Link: "#88c0d0",
			Border: "#434c5e", Divider: "#3b4252", Trace: "#eceff4",
		},
		{
			ID: "forest", Label: "Deep Forest", Group: "dark", ColorScheme: "dark",
			Bg: "#0c1411", Surface: "#13201b", Fg: "#d2e0d9", Heading: "#edf5f0",
			Muted: "#8fa89c", Subtle: "#748f82", BodyList: "#b5c9bf", Link: "#5eead4",
			Border: "#1f332b", Divider: "#182822", Trace: "#e2f0e8",
		},
		{
			ID: "catppuccin-mocha", Label: "Catppuccin Mocha", Group: "dark", ColorScheme: "dark",
			Bg: "#1e1e2e", Surface: "#26263a", Fg: "#cdd6f4", Heading: "#f5e0dc",
			Muted: "#a6adc8", Subtle: "#9399b2", BodyList: "#bac2de", Link: "#cba6f7",
			Border: "#313244", Divider: "#2a2b3d", Trace: "#cdd6f4",
		},
		{
			ID: "gruvbox-dark", Label: "Gruvbox Dark", Group: "dark", ColorScheme: "dark",
			Bg: "#282828", Surface: "#32302f", Fg: "#ebdbb2", Heading: "#fbf1c7",
			Muted: "#bdae93", Subtle: "#a89984", BodyList: "#d5c4a1", Link: "#fabd2f",
			Border: "#504945", Divider: "#3c3836", Trace: "#fbf1c7",
		},
		{
			ID: "tokyo-night", Label: "Tokyo Night", Group: "dark", ColorScheme: "dark",
			Bg: "#1a1b26", Surface: "#24283b", Fg: "#c0caf5", Heading: "#e0e7ff",
			Muted: "#9aa5ce", Subtle: "#7982a9", BodyList: "#a9b1d6", Link: "#7aa2f7",
			Border: "#2f3549", Divider: "#24283b", Trace: "#c0caf5",
		},
		{
			ID: "dracula", Label: "Dracula", Group: "dark", ColorScheme: "dark",
			Bg: "#282a36", Surface: "#313444", Fg: "#f8f8f2", Heading: "#ffffff",
			Muted: "#b6b9d0", Subtle: "#8d92b5", BodyList: "#e2e4f0", Link: "#bd93f9",
			Border: "#44475a", Divider: "#383b4d", Trace: "#f8f8f2",
		},
		{
			ID: "rose-pine", Label: "Rosé Pine", Group: "dark", ColorScheme: "dark",
			Bg: "#191724", Surface: "#1f1d2e", Fg: "#e0def4", Heading: "#f6f5ff",
			Muted: "#a7a3c2", Subtle: "#908caa", BodyList: "#c9c5e0", Link: "#ebbcba",
			Border: "#26233a", Divider: "#21202e", Trace: "#e0def4",
		},
		{
			ID: "oled-midnight", Label: "OLED Midnight", Group: "dark", ColorScheme: "dark",
			Bg: "#000000", Surface: "#0c0c0e", Fg: "#d4d4d8", Heading: "#fafafa",
			Muted: "#a1a1aa", Subtle: "#71717a", BodyList: "#c4c4cc", Link: "#38bdf8",
			Border: "#27272a", Divider: "#18181b", Trace: "#f4f4f5",
		},
		{
			ID: "phosphor-crt", Label: "Phosphor CRT", Group: "dark", ColorScheme: "dark",
			Bg: "#11100b", Surface: "#1a1710", Fg: "#e6c88a", Heading: "#ffe2a3",
			Muted: "#b8995a", Subtle: "#947a44", BodyList: "#d9b873", Link: "#ffb000",
			Border: "#3b3019", Divider: "#2a2212", Trace: "#ffd884",
		},

		// Light palettes
		{
			ID: "slate-light", Label: "Slate Light", Group: "light", ColorScheme: "light",
			Bg: "#f8f9fa", Surface: "#ffffff", Fg: "#24292f", Heading: "#1f2328",
			Muted: "#57606a", Subtle: "#6e7781", BodyList: "#32383f", Link: "#0969da",
			Border: "#d0d7de", Divider: "#d8dee4", Trace: "#1f2328",
		},
		{
			ID: "sepia", Label: "Sepia Paper", Group: "light", ColorScheme: "light",
			Bg: "#f4ecd8", Surface: "#efe5cc", Fg: "#3b3026", Heading: "#1f1812",
			Muted: "#6b5a49", Subtle: "#7d6b59", BodyList: "#4a3c2f", Link: "#8c4a27",
			Border: "#d6c8ad", Divider: "#dfd3bc", Trace: "#2c2219",
		},
		{
			ID: "catppuccin-latte", Label: "Catppuccin Latte", Group: "light", ColorScheme: "light",
			Bg: "#eff1f5", Surface: "#e6e9ef", Fg: "#4c4f69", Heading: "#292c3c",
			Muted: "#6c6f85", Subtle: "#7c7f93", BodyList: "#5c5f77", Link: "#1e66f5",
			Border: "#ccd0da", Divider: "#dce0e8", Trace: "#4c4f69",
		},
		{
			ID: "gruvbox-light", Label: "Gruvbox Light", Group: "light", ColorScheme: "light",
			Bg: "#fbf1c7", Surface: "#f2e5bc", Fg: "#3c3836", Heading: "#282828",
			Muted: "#665c54", Subtle: "#7c6f64", BodyList: "#504945", Link: "#af3a03",
			Border: "#d5c4a1", Divider: "#ebdbb2", Trace: "#282828",
		},
		{
			ID: "rose-pine-dawn", Label: "Rosé Pine Dawn", Group: "light", ColorScheme: "light",
			Bg: "#faf4ed", Surface: "#fffaf3", Fg: "#575279", Heading: "#2e2a4a",
			Muted: "#797593", Subtle: "#9893a5", BodyList: "#656085", Link: "#b4637a",
			Border: "#dfdad9", Divider: "#f2e9e1", Trace: "#464166",
		},
		{
			ID: "broadsheet", Label: "Broadsheet", Group: "light", ColorScheme: "light",
			Bg: "#f9f8f4", Surface: "#f1efe8", Fg: "#1c1b18", Heading: "#0f0e0c",
			Muted: "#55524b", Subtle: "#6e6a61", BodyList: "#2d2b26", Link: "#9b2226",
			Border: "#d6d2c7", Divider: "#e4e0d5", Trace: "#1c1b18",
		},
	}

	fonts = []themeFont{
		{
			ID:           "garamond",
			Label:        "EB Garamond (Default)",
			Group:        "serif",
			Stack:        `"EB Garamond", "Apple Garamond", "Hoefler Text", Baskerville, Palatino, serif`,
			GoogleFamily: "EB+Garamond:ital,wght@0,400;0,500;0,600;1,400",
		},
		{
			ID:    "georgia",
			Label: "Georgia Serif",
			Group: "serif",
			Stack: `Georgia, Cambria, "Times New Roman", Times, serif`,
		},
		{
			ID:           "newsreader",
			Label:        "Newsreader",
			Group:        "serif",
			Stack:        `"Newsreader", "Iowan Old Style", Baskerville, serif`,
			GoogleFamily: "Newsreader:ital,opsz,wght@0,6..72,400;0,6..72,500;0,6..72,600;1,6..72,400",
		},
		{
			ID:           "playfair",
			Label:        "Playfair Display",
			Group:        "serif",
			Stack:        `"Playfair Display", Didot, "Bodoni MT", serif`,
			GoogleFamily: "Playfair+Display:ital,wght@0,400;0,500;0,600;1,400",
		},
		{
			ID:    "charter",
			Label: "Charter / Palatino",
			Group: "serif",
			Stack: `Charter, "Bitstream Charter", "Palatino Linotype", Palatino, serif`,
		},
		{
			ID:    "sans",
			Label: "System Sans",
			Group: "sans",
			Stack: `-apple-system, BlinkMacSystemFont, "Segoe UI", Helvetica, Arial, sans-serif`,
		},
		{
			ID:           "inter",
			Label:        "Inter",
			Group:        "sans",
			Stack:        `"Inter", -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif`,
			GoogleFamily: "Inter:wght@400;500;600",
		},
		{
			ID:           "space-grotesk",
			Label:        "Space Grotesk",
			Group:        "sans",
			Stack:        `"Space Grotesk", Futura, "Avenir Next", sans-serif`,
			GoogleFamily: "Space+Grotesk:wght@400;500;600",
		},
		{
			ID:           "atkinson",
			Label:        "Atkinson Hyperlegible",
			Group:        "sans",
			Stack:        `"Atkinson Hyperlegible", Verdana, sans-serif`,
			GoogleFamily: "Atkinson+Hyperlegible:ital,wght@0,400;0,700;1,400",
		},
		{
			ID:    "mono",
			Label: "System Mono",
			Group: "mono",
			Stack: `ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace`,
		},
		{
			ID:           "jetbrains-mono",
			Label:        "JetBrains Mono",
			Group:        "mono",
			Stack:        `"JetBrains Mono", ui-monospace, SFMono-Regular, Menlo, monospace`,
			GoogleFamily: "JetBrains+Mono:ital,wght@0,400;0,500;0,600;1,400",
		},
		{
			ID:           "courier-prime",
			Label:        "Courier Prime",
			Group:        "mono",
			Stack:        `"Courier Prime", "American Typewriter", "Courier New", monospace`,
			GoogleFamily: "Courier+Prime:ital,wght@0,400;0,700;1,400",
		},
	}

	accents = []themeAccent{
		{ID: "default", Label: "Palette Default", Color: ""},
		{ID: "sky", Label: "Sky", Color: "#79c0ff"},
		{ID: "emerald", Label: "Emerald", Color: "#3fb950"},
		{ID: "amber", Label: "Amber", Color: "#d29922"},
		{ID: "rose", Label: "Rose", Color: "#f778ba"},
		{ID: "violet", Label: "Violet", Color: "#bc8cff"},
		{ID: "coral", Label: "Coral", Color: "#ff7b72"},
		{ID: "teal", Label: "Teal", Color: "#2dd4bf"},
		{ID: "gold", Label: "Gold", Color: "#facc15"},
		{ID: "indigo", Label: "Indigo", Color: "#818cf8"},
		{ID: "lime", Label: "Lime", Color: "#a3e635"},
		{ID: "crimson", Label: "Crimson", Color: "#e11d48"},
	}

	widthOptions = []themeOption{
		{ID: "compact", Label: "Compact (560px)", Value: "560px"},
		{ID: "default", Label: "Default (660px)", Value: "660px"},
		{ID: "wide", Label: "Wide (820px)", Value: "820px"},
	}

	scaleOptions = []themeOption{
		{ID: "compact", Label: "Compact", Value: "0.96rem"},
		{ID: "default", Label: "Default", Value: "1.08rem"},
		{ID: "comfortable", Label: "Comfortable", Value: "1.20rem"},
	}

	panelStyleOptions = []themeOption{
		{ID: "left-bar", Label: "Left Bar"},
		{ID: "card", Label: "Card"},
		{ID: "minimal", Label: "Minimal"},
		{ID: "technical", Label: "Technical Dashed"},
	}

	textureOptions = []themeOption{
		{ID: "none", Label: "None"},
		{ID: "dots", Label: "Dot Grid"},
		{ID: "grid", Label: "Fine Grid"},
		{ID: "glow", Label: "Top Accent Glow"},
		{ID: "scanlines", Label: "Subtle Scanlines"},
	}

	headingStyleOptions = []themeOption{
		{ID: "default", Label: "Default"},
		{ID: "italic", Label: "Italic"},
		{ID: "uppercase", Label: "Uppercase Tracked"},
		{ID: "mono", Label: "Monospace"},
	}

	linkStyleOptions = []themeOption{
		{ID: "hover", Label: "Hover Underline"},
		{ID: "always", Label: "Always Underlined"},
		{ID: "dotted", Label: "Dotted Underline"},
	}

	difficultyOptions = []themeOption{
		{ID: "chill", Label: "Chill (~68-bit, ~2-5s)"},
		{ID: "medium", Label: "Medium (~76-bit, ~5-15s)"},
		{ID: "spicy", Label: "Spicy (~84-bit, ~15-45s)"},
	}

	placementOptions = []themeOption{
		{ID: "top", Label: "Top (below header)"},
		{ID: "middle", Label: "Middle (above self-inspection)"},
		{ID: "bottom", Label: "Bottom (above links)"},
	}
)

func palettesByGroup(group string) []themePalette {
	var out []themePalette
	for _, p := range palettes {
		if p.Group == group {
			out = append(out, p)
		}
	}
	return out
}

func googleFontsURLFor(families ...string) template.URL {
	var parts []string
	for _, f := range families {
		if f != "" {
			parts = append(parts, "family="+f)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return template.URL("https://fonts.googleapis.com/css2?" + strings.Join(parts, "&") + "&display=swap")
}

func allAdminGoogleFontsURL() template.URL {
	var families []string
	for _, f := range fonts {
		if f.GoogleFamily != "" {
			families = append(families, f.GoogleFamily)
		}
	}
	return googleFontsURLFor(families...)
}

type themeStore struct {
	mu    sync.RWMutex
	state themeState
}

func newThemeStore() *themeStore {
	return &themeStore{
		state: defaultThemeState(),
	}
}

func defaultThemeState() themeState {
	return themeState{
		Palette:              "github-dark",
		Font:                 "garamond",
		Accent:               "default",
		Width:                "default",
		Scale:                "default",
		PanelStyle:           "left-bar",
		Texture:              "none",
		HeadingStyle:         "default",
		LinkStyle:            "hover",
		FactorizerEnabled:    false,
		FactorizerDifficulty: "medium",
		FactorizerPlacement:  "top",
	}
}

func findPalette(id string) (themePalette, bool) {
	for _, p := range palettes {
		if p.ID == id {
			return p, true
		}
	}
	return palettes[0], false
}

func findFont(id string) (themeFont, bool) {
	for _, f := range fonts {
		if f.ID == id {
			return f, true
		}
	}
	return fonts[0], false
}

func findAccent(id string) (themeAccent, bool) {
	for _, a := range accents {
		if a.ID == id {
			return a, true
		}
	}
	return accents[0], false
}

func findOption(opts []themeOption, id string) (themeOption, bool) {
	for _, o := range opts {
		if o.ID == id {
			return o, true
		}
	}
	return opts[0], false
}

func sanitizeHex(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", true
	}
	if !strings.HasPrefix(s, "#") {
		s = "#" + s
	}
	if !hexColorRe.MatchString(s) {
		return "", false
	}
	return strings.ToLower(s), true
}

func sanitizeText(raw string, maxRunes int) string {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	runes := []rune(s)
	if len(runes) > maxRunes {
		s = string(runes[:maxRunes])
	}
	return strings.TrimSpace(s)
}

func (s *themeStore) get() themeState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *themeStore) resolve() resolvedTheme {
	st := s.get()
	p, _ := findPalette(st.Palette)
	f, _ := findFont(st.Font)
	a, _ := findAccent(st.Accent)
	wOpt, _ := findOption(widthOptions, st.Width)
	scOpt, _ := findOption(scaleOptions, st.Scale)

	link := p.Link
	if st.Accent == "custom" && hexColorRe.MatchString(st.CustomAccent) {
		link = st.CustomAccent
	} else if a.Color != "" {
		link = a.Color
	}

	tagline := st.CustomTagline
	if tagline == "" {
		tagline = defaultTagline
	}

	return resolvedTheme{
		State:          st,
		ColorScheme:    template.CSS(p.ColorScheme),
		Bg:             template.CSS(p.Bg),
		Surface:        template.CSS(p.Surface),
		Fg:             template.CSS(p.Fg),
		Heading:        template.CSS(p.Heading),
		Muted:          template.CSS(p.Muted),
		Subtle:         template.CSS(p.Subtle),
		BodyList:       template.CSS(p.BodyList),
		Link:           template.CSS(link),
		Border:         template.CSS(p.Border),
		Divider:        template.CSS(p.Divider),
		Trace:          template.CSS(p.Trace),
		FontStack:      template.CSS(f.Stack),
		GoogleFontsURL: googleFontsURLFor(f.GoogleFamily),
		MaxWidth:       template.CSS(wOpt.Value),
		FontSize:       template.CSS(scOpt.Value),
		Tagline:        tagline,
	}
}

type themePatch struct {
	Palette              *string `json:"palette"`
	Font                 *string `json:"font"`
	Accent               *string `json:"accent"`
	CustomAccent         *string `json:"custom_accent"`
	Width                *string `json:"width"`
	Scale                *string `json:"scale"`
	PanelStyle           *string `json:"panel_style"`
	Texture              *string `json:"texture"`
	HeadingStyle         *string `json:"heading_style"`
	LinkStyle            *string `json:"link_style"`
	StatusBanner         *string `json:"status_banner"`
	CustomTagline        *string `json:"custom_tagline"`
	HideTrace            *bool   `json:"hide_trace"`
	HideHow              *bool   `json:"hide_how"`
	HideSelf             *bool   `json:"hide_self"`
	HideLinks            *bool   `json:"hide_links"`
	FactorizerEnabled    *bool   `json:"factorizer_enabled"`
	FactorizerDifficulty *string `json:"factorizer_difficulty"`
	FactorizerPlacement  *string `json:"factorizer_placement"`
}

func themePatchFromForm(v url.Values) themePatch {
	var p themePatch
	setStr := func(key string, dst **string) {
		if _, ok := v[key]; ok {
			val := v.Get(key)
			*dst = &val
		}
	}
	setStr("palette", &p.Palette)
	setStr("font", &p.Font)
	setStr("accent", &p.Accent)
	setStr("custom_accent", &p.CustomAccent)
	setStr("width", &p.Width)
	setStr("scale", &p.Scale)
	setStr("panel_style", &p.PanelStyle)
	setStr("texture", &p.Texture)
	setStr("heading_style", &p.HeadingStyle)
	setStr("link_style", &p.LinkStyle)
	setStr("status_banner", &p.StatusBanner)
	setStr("custom_tagline", &p.CustomTagline)
	setStr("factorizer_difficulty", &p.FactorizerDifficulty)
	setStr("factorizer_placement", &p.FactorizerPlacement)

	fullForm := v.Get("form_full") == "1"
	setBool := func(key string, dst **bool) {
		if _, ok := v[key]; ok {
			b := v.Get(key) == "1" || strings.EqualFold(v.Get(key), "true") || strings.EqualFold(v.Get(key), "on")
			*dst = &b
		} else if fullForm {
			b := false
			*dst = &b
		}
	}
	setBool("hide_trace", &p.HideTrace)
	setBool("hide_how", &p.HideHow)
	setBool("hide_self", &p.HideSelf)
	setBool("hide_links", &p.HideLinks)
	setBool("factorizer_enabled", &p.FactorizerEnabled)

	return p
}

func (s *themeStore) apply(patch themePatch, actor string) (themeState, error) {
	next := s.get()

	if patch.Palette != nil && *patch.Palette != "" {
		if _, ok := findPalette(*patch.Palette); !ok {
			return themeState{}, fmt.Errorf("invalid palette %q", *patch.Palette)
		}
		next.Palette = *patch.Palette
	}
	if patch.Font != nil && *patch.Font != "" {
		if _, ok := findFont(*patch.Font); !ok {
			return themeState{}, fmt.Errorf("invalid font %q", *patch.Font)
		}
		next.Font = *patch.Font
	}
	if patch.CustomAccent != nil {
		clean, ok := sanitizeHex(*patch.CustomAccent)
		if !ok {
			return themeState{}, fmt.Errorf("invalid custom_accent hex %q", *patch.CustomAccent)
		}
		next.CustomAccent = clean
	}
	if patch.Accent != nil && *patch.Accent != "" {
		if *patch.Accent == "custom" {
			if next.CustomAccent == "" {
				return themeState{}, fmt.Errorf("custom accent requires a valid #rrggbb custom_accent")
			}
			next.Accent = "custom"
		} else {
			if _, ok := findAccent(*patch.Accent); !ok {
				return themeState{}, fmt.Errorf("invalid accent %q", *patch.Accent)
			}
			next.Accent = *patch.Accent
		}
	}
	if patch.Width != nil && *patch.Width != "" {
		if _, ok := findOption(widthOptions, *patch.Width); !ok {
			return themeState{}, fmt.Errorf("invalid width %q", *patch.Width)
		}
		next.Width = *patch.Width
	}
	if patch.Scale != nil && *patch.Scale != "" {
		if _, ok := findOption(scaleOptions, *patch.Scale); !ok {
			return themeState{}, fmt.Errorf("invalid scale %q", *patch.Scale)
		}
		next.Scale = *patch.Scale
	}
	if patch.PanelStyle != nil && *patch.PanelStyle != "" {
		if _, ok := findOption(panelStyleOptions, *patch.PanelStyle); !ok {
			return themeState{}, fmt.Errorf("invalid panel_style %q", *patch.PanelStyle)
		}
		next.PanelStyle = *patch.PanelStyle
	}
	if patch.Texture != nil && *patch.Texture != "" {
		if _, ok := findOption(textureOptions, *patch.Texture); !ok {
			return themeState{}, fmt.Errorf("invalid texture %q", *patch.Texture)
		}
		next.Texture = *patch.Texture
	}
	if patch.HeadingStyle != nil && *patch.HeadingStyle != "" {
		if _, ok := findOption(headingStyleOptions, *patch.HeadingStyle); !ok {
			return themeState{}, fmt.Errorf("invalid heading_style %q", *patch.HeadingStyle)
		}
		next.HeadingStyle = *patch.HeadingStyle
	}
	if patch.LinkStyle != nil && *patch.LinkStyle != "" {
		if _, ok := findOption(linkStyleOptions, *patch.LinkStyle); !ok {
			return themeState{}, fmt.Errorf("invalid link_style %q", *patch.LinkStyle)
		}
		next.LinkStyle = *patch.LinkStyle
	}
	if patch.StatusBanner != nil {
		next.StatusBanner = sanitizeText(*patch.StatusBanner, 140)
	}
	if patch.CustomTagline != nil {
		next.CustomTagline = sanitizeText(*patch.CustomTagline, 240)
	}
	if patch.HideTrace != nil {
		next.HideTrace = *patch.HideTrace
	}
	if patch.HideHow != nil {
		next.HideHow = *patch.HideHow
	}
	if patch.HideSelf != nil {
		next.HideSelf = *patch.HideSelf
	}
	if patch.HideLinks != nil {
		next.HideLinks = *patch.HideLinks
	}
	if patch.FactorizerEnabled != nil {
		next.FactorizerEnabled = *patch.FactorizerEnabled
	}
	if patch.FactorizerDifficulty != nil && *patch.FactorizerDifficulty != "" {
		if _, ok := findOption(difficultyOptions, *patch.FactorizerDifficulty); !ok {
			return themeState{}, fmt.Errorf("invalid factorizer_difficulty %q", *patch.FactorizerDifficulty)
		}
		next.FactorizerDifficulty = *patch.FactorizerDifficulty
	}
	if patch.FactorizerPlacement != nil && *patch.FactorizerPlacement != "" {
		if _, ok := findOption(placementOptions, *patch.FactorizerPlacement); !ok {
			return themeState{}, fmt.Errorf("invalid factorizer_placement %q", *patch.FactorizerPlacement)
		}
		next.FactorizerPlacement = *patch.FactorizerPlacement
	}

	if actor == "" {
		actor = "admin"
	}
	next.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	next.UpdatedBy = actor

	s.mu.Lock()
	s.state = next
	s.mu.Unlock()
	return next, nil
}

func (s *themeStore) reset(actor string) themeState {
	if actor == "" {
		actor = "admin"
	}
	next := defaultThemeState()
	next.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	next.UpdatedBy = actor
	s.mu.Lock()
	s.state = next
	s.mu.Unlock()
	return next
}
