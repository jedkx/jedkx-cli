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

// NoxColor is the mascot's foreground in both the launcher and Claude.
func (p Palette) NoxColor() string {
	if p.ID == "jedkx" {
		return "#e8e8eb"
	}
	return p.Text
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
