package config

// Palette supplies the colors shared by the launcher, Claude, and Terminal.
type Palette struct {
	ID, Name, Description            string
	Classic, Light                   bool
	Background, Text, Muted, Dim     string
	Accent, Border, Success          string
	Warning, Error                   string
	ChartAccent, FlowchartAccent     string
	Prompt, PromptHover, Reply, Code string
	Selection                        string
	Divider                          string
	ANSI                             [16]string
}

var classic = Palette{
	ID: "jedkx-classic", Name: "jedkx Classic", Description: "Near-black · bright red",
	Classic:    true,
	Background: "#020202", Text: "#f5f5f5", Muted: "#bdbdbd", Dim: "#6b6b6b",
	Accent: DefaultAccentColor, Border: "#5e5e5e", Success: "#00ff00", Warning: "#ffaa00", Error: DefaultAccentColor,
	ChartAccent: "#72dfc9", FlowchartAccent: "#f0bb76",
	Prompt: "#4c1614", PromptHover: "#601e1b", Reply: "#141619", Code: "#202936", Selection: "#220808",
	ANSI: [16]string{
		"#020202", "#d63832", "#2ecc71", "#ffaa00", "#9a9a9a", "#bdbdbd", "#bdbdbd", "#d6d6d6",
		"#5e5e5e", DefaultAccentColor, "#5fe39a", "#ffc94d", "#c8c8c8", "#e0e0e0", "#e0e0e0", "#f5f5f5",
	},
}

var palettes = [...]Palette{
	classic,
	classicVariant(Palette{
		ID: "classic-cyan", Name: "Classic Cyan", Description: "Black · cyan and honey",
		Accent: "#56dfff", Border: "#366779",
		Prompt: "#153a46", PromptHover: "#1e4c5c", Selection: "#1c4253",
		ChartAccent: "#f0c37a", FlowchartAccent: "#a6d6ab",
	}),
	classicVariant(Palette{
		ID: "classic-violet", Name: "Classic Violet", Description: "Black · violet and mint",
		Accent: "#c5a1ff", Border: "#645082",
		Prompt: "#37265a", PromptHover: "#48326c", Selection: "#45305d",
		ChartAccent: "#77dfc4", FlowchartAccent: "#f3b68e",
	}),
	classicVariant(Palette{
		ID: "classic-amber", Name: "Classic Amber", Description: "Black · amber and sky blue",
		Accent: "#ffc266", Border: "#795932",
		Prompt: "#412915", PromptHover: "#533720", Selection: "#49341e",
		ChartAccent: "#7ec7fa", FlowchartAccent: "#9dd6a5",
	}),
	{
		ID: "jedkx", Name: "jedkx", Description: "Charcoal · bright teal",
		Background: "#101216", Text: "#e5e7ec", Muted: "#a6adb9", Dim: "#7d8490",
		Accent: "#55e6c1", Border: "#46566b", Success: "#68e49a", Warning: "#ffd070", Error: "#ff768b",
		ChartAccent: "#8abaff", FlowchartAccent: "#d7adff",
		Prompt: "#25445c", PromptHover: "#325974", Reply: "#1c2230", Code: "#29263d", Selection: "#234d47",
		ANSI: [16]string{
			"#191b20", "#e06c75", "#98c379", "#e5c07b", "#61afef", "#c678dd", "#56b6c2", "#abb2bf",
			"#5c6370", "#ff848f", "#afd88e", "#f1ce88", "#80c2ff", "#dc99ee", "#79d2dd", "#e4e9f0",
		},
	},
	{
		ID: "catppuccin-mocha", Name: "Catppuccin Mocha", Description: "Ink violet · lavender",
		Background: "#171521", Text: "#e8e1f5", Muted: "#c4b9d5", Dim: "#aa9dbd",
		Accent: "#cba6f7", Border: "#624e7b", Success: "#a6e3a1", Warning: "#f9e2af", Error: "#f38ba8",
		ChartAccent: "#fab38e", FlowchartAccent: "#a8c0ff",
		Prompt: "#234653", PromptHover: "#305968", Reply: "#272036", Code: "#30364e", Selection: "#493560",
		Divider: "#3d334e",
		ANSI: [16]string{
			"#45475a", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#f5c2e7", "#94e2d5", "#bac2de",
			"#585b70", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#f5c2e7", "#94e2d5", "#a6adc8",
		},
	},
	{
		ID: "nord", Name: "Nord", Description: "Deep slate · ice blue",
		Background: "#212a35", Text: "#eceff4", Muted: "#c1d0df", Dim: "#9bafc4",
		Accent: "#88c0d0", Border: "#4d687c", Success: "#a3be8c", Warning: "#ebcb8b", Error: "#e38993",
		ChartAccent: "#ebcb8b", FlowchartAccent: "#acd5a0",
		Prompt: "#5a4437", PromptHover: "#6b5343", Reply: "#2d3c4e", Code: "#354d42", Selection: "#2b5061",
		Divider: "#384a5c",
		ANSI: [16]string{
			"#3b4252", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#88c0d0", "#e5e9f0",
			"#4c566a", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#8fbcbb", "#eceff4",
		},
	},
	{
		ID: "rose-pine-dawn", Name: "Rosé Pine Dawn", Description: "Ivory paper · plum",
		Light:      true,
		Background: "#f1e8df", Text: "#3e314d", Muted: "#68556e", Dim: "#725e72",
		Accent: "#61508c", Border: "#aa93a4", Success: "#286983", Warning: "#8c5816", Error: "#9c3e59",
		ChartAccent: "#256c63", FlowchartAccent: "#9b4f3f",
		Prompt: "#dac0d1", PromptHover: "#cfadc3", Reply: "#fffbf5", Code: "#dce8e4", Selection: "#dfcddd",
		Divider: "#d1bdc5",
		ANSI: [16]string{
			"#f2e6db", "#9c3e59", "#286983", "#8c5816", "#316e79", "#61508c", "#82504b", "#3e314d",
			"#725e72", "#a14d67", "#286983", "#8c5816", "#356776", "#61508c", "#82504b", "#3e314d",
		},
	},
}

func classicVariant(variant Palette) Palette {
	p := classic
	p.ID, p.Name, p.Description = variant.ID, variant.Name, variant.Description
	p.Accent, p.Border = variant.Accent, variant.Border
	p.Prompt, p.PromptHover, p.Selection = variant.Prompt, variant.PromptHover, variant.Selection
	p.ChartAccent, p.FlowchartAccent = variant.ChartAccent, variant.FlowchartAccent
	return p
}

func Palettes() []Palette { return append([]Palette(nil), palettes[:]...) }

func (c Config) Palette() Palette {
	for _, palette := range palettes {
		if c.Theme == palette.ID {
			return palette
		}
	}
	return classic
}
