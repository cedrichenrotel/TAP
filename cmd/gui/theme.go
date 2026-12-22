package main

import (
	_ "embed"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// 1. On intègre le fichier .ttf directement dans le code compilé
//go:embed assets/fonts/Schoolbell-Regular.ttf
var schoolbellBytes []byte

var schoolbellFont = &fyne.StaticResource{
	StaticName:    "Schoolbell-Regular.ttf",
	StaticContent: schoolbellBytes,
}

// 2. On déclare notre structure de thème
type monTheme struct{}

// 3. On indique quelle police utiliser (ici, toujours Schoolbell, peu importe le style)
func (m monTheme) Font(style fyne.TextStyle) fyne.Resource {
	return schoolbellFont
}

// 4. On conserve tout le reste par défaut (couleurs, icônes, tailles)
func (m monTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	return theme.DefaultTheme().Color(name, variant)
}

func (m monTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (m monTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}
