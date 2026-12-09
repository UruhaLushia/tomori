package kit

import "github.com/egoist/mygo/ui"

var (
	FontsVersion  = ui.NewSignal(0)
	interfaceFont string
	logFont       = "monospace"
)

func SetFonts(family, logs string) {
	if logs == "" {
		logs = "monospace"
	}
	if interfaceFont != family || logFont != logs {
		interfaceFont, logFont = family, logs
		FontsVersion.Update(func(v int) int { return v + 1 })
		refreshTheme()
	}
}

func LogFont() string { return logFont }
