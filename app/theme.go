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
			Bg: "#2e3440", Surface: "#3b4252", Fg: "#e5e9f0", Heading: "#eceff4",
			Muted: "#b6c2d1", Subtle: "#a3b1c4", BodyList: "#d8dee9", Link: "#88c0d0",
			Border: "#434c5e", Divider: "#3b4252", Trace: "#eceff4",
		},
		{
			ID: "forest", Label: "Deep Forest", Group: "dark", ColorScheme: "dark",
			Bg: "#0c1411", Surface: "#13201b", Fg: "#d2e0d9", Heading: "#edf5f0",
			Muted: "#9ab3a7", Subtle: "#87a396", BodyList: "#b5c9bf", Link: "#5eead4",
			Border: "#1f332b", Divider: "#182822", Trace: "#e2f0e8",
		},
		{
			ID: "catppuccin-mocha", Label: "Catppuccin Mocha", Group: "dark", ColorScheme: "dark",
			Bg: "#1e1e2e", Surface: "#26263a", Fg: "#cdd6f4", Heading: "#f5e0dc",
			Muted: "#aeb5d0", Subtle: "#9da4bf", BodyList: "#bac2de", Link: "#cba6f7",
			Border: "#313244", Divider: "#2a2b3d", Trace: "#cdd6f4",
		},
		{
			ID: "gruvbox-dark", Label: "Gruvbox Dark", Group: "dark", ColorScheme: "dark",
			Bg: "#282828", Surface: "#32302f", Fg: "#ebdbb2", Heading: "#fbf1c7",
			Muted: "#c5b69b", Subtle: "#b3a48c", BodyList: "#d5c4a1", Link: "#fabd2f",
			Border: "#504945", Divider: "#3c3836", Trace: "#fbf1c7",
		},
		{
			ID: "tokyo-night", Label: "Tokyo Night", Group: "dark", ColorScheme: "dark",
			Bg: "#1a1b26", Surface: "#24283b", Fg: "#c8d3f5", Heading: "#e0e7ff",
			Muted: "#a3aed6", Subtle: "#909bc4", BodyList: "#b4c0e8", Link: "#7aa2f7",
			Border: "#2f3549", Divider: "#24283b", Trace: "#c8d3f5",
		},
		{
			ID: "dracula", Label: "Dracula", Group: "dark", ColorScheme: "dark",
			Bg: "#282a36", Surface: "#313444", Fg: "#f8f8f2", Heading: "#ffffff",
			Muted: "#c0c3d9", Subtle: "#a8acc7", BodyList: "#e2e4f0", Link: "#bd93f9",
			Border: "#44475a", Divider: "#383b4d", Trace: "#f8f8f2",
		},
		{
			ID: "rose-pine", Label: "Rosé Pine", Group: "dark", ColorScheme: "dark",
			Bg: "#191724", Surface: "#1f1d2e", Fg: "#e0def4", Heading: "#f6f5ff",
			Muted: "#b0acc9", Subtle: "#9d99b8", BodyList: "#c9c5e0", Link: "#ebbcba",
			Border: "#26233a", Divider: "#21202e", Trace: "#e0def4",
		},
		{
			ID: "oled-midnight", Label: "OLED Midnight", Group: "dark", ColorScheme: "dark",
			Bg: "#000000", Surface: "#0c0c0e", Fg: "#e4e4e7", Heading: "#fafafa",
			Muted: "#a8a8b2", Subtle: "#8e8e99", BodyList: "#d4d4d8", Link: "#38bdf8",
			Border: "#27272a", Divider: "#18181b", Trace: "#f4f4f5",
		},
		{
			ID: "phosphor-crt", Label: "Phosphor CRT", Group: "dark", ColorScheme: "dark",
			Bg: "#11100b", Surface: "#1a1710", Fg: "#eed296", Heading: "#ffe6ad",
			Muted: "#c4a564", Subtle: "#ab8d50", BodyList: "#e0c280", Link: "#ffb000",
			Border: "#3b3019", Divider: "#2a2212", Trace: "#ffe099",
		},

		// Dark ROYGBIV palettes (rich colored backgrounds, WCAG AAA text)
		{
			ID: "crimson-velvet", Label: "Crimson Velvet (R)", Group: "dark-roygbiv", ColorScheme: "dark",
			Bg: "#1f0a0e", Surface: "#2d1016", Fg: "#fae8eb", Heading: "#fff5f7",
			Muted: "#dbb4bc", Subtle: "#c79aa3", BodyList: "#f0d3d9", Link: "#ff9eb2",
			Border: "#4a1d26", Divider: "#38151c", Trace: "#fff0f3",
		},
		{
			ID: "burnt-ember", Label: "Burnt Ember (O)", Group: "dark-roygbiv", ColorScheme: "dark",
			Bg: "#1f1108", Surface: "#2e1a0d", Fg: "#faede2", Heading: "#fff7f0",
			Muted: "#dbc0aa", Subtle: "#c7a68d", BodyList: "#f0dbc8", Link: "#ffb86c",
			Border: "#4d2d18", Divider: "#3b2212", Trace: "#fff2e6",
		},
		{
			ID: "ochre-night", Label: "Ochre Night (Y)", Group: "dark-roygbiv", ColorScheme: "dark",
			Bg: "#1a1707", Surface: "#26220c", Fg: "#f7f3dc", Heading: "#fffce8",
			Muted: "#d4cba1", Subtle: "#bfb486", BodyList: "#ebe4c0", Link: "#f5df66",
			Border: "#453e18", Divider: "#332e12", Trace: "#fcf8e1",
		},
		{
			ID: "emerald-moss", Label: "Emerald Moss (G)", Group: "dark-roygbiv", ColorScheme: "dark",
			Bg: "#071a12", Surface: "#0e291d", Fg: "#e4f7ee", Heading: "#f2fff9",
			Muted: "#a4ccb9", Subtle: "#8ab8a3", BodyList: "#cde8db", Link: "#6ee7b7",
			Border: "#1b4532", Divider: "#133325", Trace: "#ebfff5",
		},
		{
			ID: "cobalt-abyss", Label: "Cobalt Abyss (B)", Group: "dark-roygbiv", ColorScheme: "dark",
			Bg: "#081426", Surface: "#0f213d", Fg: "#e6f1ff", Heading: "#f5f9ff",
			Muted: "#a8c1e0", Subtle: "#8faed4", BodyList: "#cfe0f7", Link: "#7dd3fc",
			Border: "#1d3861", Divider: "#14294a", Trace: "#edf5ff",
		},
		{
			ID: "indigo-twilight", Label: "Indigo Twilight (I)", Group: "dark-roygbiv", ColorScheme: "dark",
			Bg: "#110e2b", Surface: "#1b1640", Fg: "#eceaff", Heading: "#f7f5ff",
			Muted: "#b6b1de", Subtle: "#9e98cf", BodyList: "#d9d6fa", Link: "#a5b4fc",
			Border: "#2f2866", Divider: "#231d4f", Trace: "#f1f0ff",
		},
		{
			ID: "plum-nocturne", Label: "Plum Nocturne (V)", Group: "dark-roygbiv", ColorScheme: "dark",
			Bg: "#1c0c26", Surface: "#2a1338", Fg: "#f6e8ff", Heading: "#fcf5ff",
			Muted: "#d0b3e0", Subtle: "#bc99cf", BodyList: "#e8d1f7", Link: "#e9a8ff",
			Border: "#46225c", Divider: "#361947", Trace: "#f8edff",
		},

		// Light palettes
		{
			ID: "slate-light", Label: "Slate Light", Group: "light", ColorScheme: "light",
			Bg: "#f8f9fa", Surface: "#ffffff", Fg: "#1f2328", Heading: "#111417",
			Muted: "#4b535c", Subtle: "#57606a", BodyList: "#24292f", Link: "#0550ae",
			Border: "#d0d7de", Divider: "#d8dee4", Trace: "#1f2328",
		},
		{
			ID: "sepia", Label: "Sepia Paper", Group: "light", ColorScheme: "light",
			Bg: "#f4ecd8", Surface: "#efe5cc", Fg: "#2c231b", Heading: "#1a140f",
			Muted: "#57483a", Subtle: "#615142", BodyList: "#362b22", Link: "#7a3b1b",
			Border: "#d6c8ad", Divider: "#dfd3bc", Trace: "#241c15",
		},
		{
			ID: "catppuccin-latte", Label: "Catppuccin Latte", Group: "light", ColorScheme: "light",
			Bg: "#eff1f5", Surface: "#e6e9ef", Fg: "#2e3142", Heading: "#1c1e29",
			Muted: "#51546b", Subtle: "#5c6078", BodyList: "#383b4f", Link: "#1652c7",
			Border: "#ccd0da", Divider: "#dce0e8", Trace: "#2e3142",
		},
		{
			ID: "gruvbox-light", Label: "Gruvbox Light", Group: "light", ColorScheme: "light",
			Bg: "#fbf1c7", Surface: "#f2e5bc", Fg: "#282828", Heading: "#1d1d1d",
			Muted: "#574e47", Subtle: "#61574f", BodyList: "#363230", Link: "#9d3202",
			Border: "#d5c4a1", Divider: "#ebdbb2", Trace: "#282828",
		},
		{
			ID: "rose-pine-dawn", Label: "Rosé Pine Dawn", Group: "light", ColorScheme: "light",
			Bg: "#faf4ed", Surface: "#fffaf3", Fg: "#383452", Heading: "#231f3b",
			Muted: "#5e5a78", Subtle: "#686482", BodyList: "#423e5e", Link: "#963651",
			Border: "#dfdad9", Divider: "#f2e9e1", Trace: "#322e4a",
		},
		{
			ID: "broadsheet", Label: "Broadsheet", Group: "light", ColorScheme: "light",
			Bg: "#f9f8f4", Surface: "#f1efe8", Fg: "#1c1b18", Heading: "#0f0e0c",
			Muted: "#4f4c45", Subtle: "#59564e", BodyList: "#262420", Link: "#8c1d20",
			Border: "#d6d2c7", Divider: "#e4e0d5", Trace: "#1c1b18",
		},

		// Light ROYGBIV palettes (soft tinted backgrounds, WCAG AAA text)
		{
			ID: "rose-quartz", Label: "Rose Quartz (R)", Group: "light-roygbiv", ColorScheme: "light",
			Bg: "#fdf2f4", Surface: "#f7e3e7", Fg: "#2e0f16", Heading: "#1c070c",
			Muted: "#693540", Subtle: "#733e49", BodyList: "#3b161f", Link: "#96122e",
			Border: "#e8c5cd", Divider: "#f0d5db", Trace: "#260b11",
		},
		{
			ID: "apricot-parchment", Label: "Apricot Parchment (O)", Group: "light-roygbiv", ColorScheme: "light",
			Bg: "#fdf4ea", Surface: "#f7e6d4", Fg: "#2b1708", Heading: "#1a0d04",
			Muted: "#69452a", Subtle: "#734e32", BodyList: "#3b220e", Link: "#91300e",
			Border: "#e8cfb8", Divider: "#f0dcc9", Trace: "#241205",
		},
		{
			ID: "buttercup-paper", Label: "Buttercup Paper (Y)", Group: "light-roygbiv", ColorScheme: "light",
			Bg: "#fbf8e2", Surface: "#f2ecc9", Fg: "#242008", Heading: "#171404",
			Muted: "#5c5425", Subtle: "#635b2c", BodyList: "#332e0f", Link: "#664f00",
			Border: "#e0d8a8", Divider: "#ebe4be", Trace: "#1f1b06",
		},
		{
			ID: "sage-meadow", Label: "Sage Meadow (G)", Group: "light-roygbiv", ColorScheme: "light",
			Bg: "#eef7f1", Surface: "#ddf0e4", Fg: "#0d261a", Heading: "#06170f",
			Muted: "#315e49", Subtle: "#396651", BodyList: "#153626", Link: "#0a5c38",
			Border: "#bddbc8", Divider: "#cfe6d8", Trace: "#0a2116",
		},
		{
			ID: "glacier-sky", Label: "Glacier Sky (B)", Group: "light-roygbiv", ColorScheme: "light",
			Bg: "#eef6fc", Surface: "#ddecf7", Fg: "#0c2038", Heading: "#061424",
			Muted: "#335578", Subtle: "#3c5f82", BodyList: "#142e4d", Link: "#0a4c91",
			Border: "#bfd8ed", Divider: "#d1e4f2", Trace: "#091b30",
		},
		{
			ID: "periwinkle-mist", Label: "Periwinkle Mist (I)", Group: "light-roygbiv", ColorScheme: "light",
			Bg: "#f1f0fc", Surface: "#e3e0f7", Fg: "#17133a", Heading: "#0d0a26",
			Muted: "#464178", Subtle: "#504b82", BodyList: "#221d4f", Link: "#3628a8",
			Border: "#ccc8eb", Divider: "#dbd8f2", Trace: "#120f30",
		},
		{
			ID: "lavender-cream", Label: "Lavender Cream (V)", Group: "light-roygbiv", ColorScheme: "light",
			Bg: "#f7f0fa", Surface: "#ecdef2", Fg: "#281136", Heading: "#190924",
			Muted: "#613e75", Subtle: "#6b4780", BodyList: "#361a47", Link: "#6a1894",
			Border: "#dcc5e8", Divider: "#e6d4f0", Trace: "#210d2e",
		},

		// High Contrast (WCAG AAA 10:1-21:1 for low vision / visually impaired)
		{
			ID: "hc-black-gold", Label: "HC Black & Gold (AAA)", Group: "high-contrast", ColorScheme: "dark",
			Bg: "#000000", Surface: "#0f0f0f", Fg: "#ffffff", Heading: "#ffffff",
			Muted: "#e5e5e5", Subtle: "#d4d4d4", BodyList: "#ffffff", Link: "#ffd700",
			Border: "#737373", Divider: "#525252", Trace: "#ffffff",
		},
		{
			ID: "hc-white-ink", Label: "HC White & Ink (AAA)", Group: "high-contrast", ColorScheme: "light",
			Bg: "#ffffff", Surface: "#f2f2f2", Fg: "#000000", Heading: "#000000",
			Muted: "#262626", Subtle: "#333333", BodyList: "#000000", Link: "#002db3",
			Border: "#595959", Divider: "#737373", Trace: "#000000",
		},
		{
			ID: "hc-navy-yellow", Label: "HC Navy & Yellow (AAA)", Group: "high-contrast", ColorScheme: "dark",
			Bg: "#001429", Surface: "#002244", Fg: "#ffffff", Heading: "#ffffff",
			Muted: "#e0ecff", Subtle: "#c7dcf7", BodyList: "#ffffff", Link: "#ffea56",
			Border: "#4d7aa8", Divider: "#335d87", Trace: "#ffffff",
		},
		{
			ID: "hc-cream-espresso", Label: "HC Cream & Espresso (AAA)", Group: "high-contrast", ColorScheme: "light",
			Bg: "#fffdf0", Surface: "#f5f0d8", Fg: "#120e07", Heading: "#000000",
			Muted: "#332a1a", Subtle: "#403521", BodyList: "#120e07", Link: "#004d40",
			Border: "#78694e", Divider: "#948466", Trace: "#120e07",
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
		{ID: "chill", Label: "Chill (~64-bit, ~3-8s)"},
		{ID: "medium", Label: "Medium (~72-bit, ~10-25s)"},
		{ID: "spicy", Label: "Spicy (~80-bit, ~30-90s)"},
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
