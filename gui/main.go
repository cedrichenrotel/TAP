package main

import (
	// "image/color"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	// // "strings"
	// "fmt"
	// // "fyne.io/fyne/v2/canvas"
	// "fyne.io/fyne/v2/container"
	// // "fyne.io/fyne/v2/theme"
	// "fyne.io/fyne/v2/widget"
    // // // "fyne.io/fyne/v2/storage"
	// xwidget "fyne.io/x/fyne/widget"
)


// func first_connection(w fyne.Window) fyne.CanvasObject {
// 	login := widget.NewEntry()
//  	login.SetPlaceHolder("Enter username...")
// 	btn := widget.NewButton("Connect", func() {
// 		fmt.Println(login.Text)
// 	})
// 	form := container.NewVBox(login, btn)
// 	sized := container.NewGridWrap(fyne.NewSize(250, form.MinSize().Height), form)
// 	return container.NewCenter(sized)
// }

func main() {
	a := app.New()
	a.Settings().SetTheme(&monTheme{})
	w := a.NewWindow("2TAP")
	w.Resize(fyne.NewSize(1500, 800))
	w.SetContent(components())

	// premiere connection : inscription avec nom est tout
	// if len(first_connection) || strings.TrimSpace(first_connection) == ""
	// {
	// 	return fmt.Println("problem cannot be connected")
	// }
	// // 1. Le chat (bas à gauche)
	// messages := widget.NewLabel("Bienvenue dans le chat !")
	// messages.Wrapping = fyne.TextWrapWord
	// zoneMessages := container.NewVScroll(messages)
	// zoneMessages.SetMinSize(fyne.NewSize(700, 120)) // Largeur 500px, hauteur 120px

	// champTexte := widget.NewEntry()
	// champTexte.SetPlaceHolder("Écrire un message...")

	// btnEnvoyer := widget.NewButton("Envoyer", func() {
	// 	if champTexte.Text != "" {
	// 		messages.SetText(messages.Text + "\nMoi : " + champTexte.Text)
	// 		champTexte.SetText("")
	// 	}
	// })

	// saisieChat := container.NewBorder(nil, nil, nil, btnEnvoyer, champTexte)
	// chatBar := container.NewBorder(
	// 	widget.NewLabel("Chat"),
	// 	saisieChat,
	// 	nil, nil,
	// 	zoneMessages,
	// )

	// // Optionnel : fond sombre semi-transparent derrière le chat pour qu'il reste lisible sur l'image
	// fondChat := canvas.NewRectangle(color.NRGBA{R: 20, G: 20, B: 20, A: 190})
	// chatAvecFond := container.NewStack(fondChat, container.NewPadded(chatBar))

	// // 2. Les boutons (bas à droite)
	// boutonsDroite := container.NewHBox(
	// 	widget.NewButton("Annuler", func() {}),
	// 	widget.NewButton("Valider", func() {}),
	// )
	// blocDroite := container.NewBorder(nil, container.NewPadded(boutonsDroite), nil, nil, nil)

	// // 3. Barre du bas superposée (chat à gauche, boutons à droite)
	// barreDuBas := container.NewBorder(nil, nil, chatAvecFond, blocDroite, nil)
	// overlay := container.NewBorder(nil, barreDuBas, nil, nil, nil)

	// // 4. L'image qui couvre toute la fenêtre
    // uri := storage.NewFileURI("test2.gif")
	// gif, err := xwidget.NewAnimatedGif(uri)
	// if err != nil {
	// 	panic(err)
	// }

	// gif.Start()

	// // img := canvas.NewImageFromFile("test.png")
	// // img.FillMode = canvas.ImageFillCover

	// // 5. Superposition : l'image au fond, l'interface par-dessus
	// content := container.NewStack(gif, overlay)

	// w.Resize(fyne.NewSize(1500, 800))
	// w.SetContent(content)
	w.ShowAndRun()
}
