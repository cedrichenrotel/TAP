package main

import (
	"fyne.io/fyne/v2"
	"fmt"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"strings"
)

func connect(w fyne.Window) fyne.CanvasObject {
	login := widget.NewEntry()
 	login.SetPlaceHolder("Enter username...")
	btn := widget.NewButton("Connect", func() {
		fmt.Println(login.Text)
		if len(login.Text) == 0 || strings.TrimSpace(login.Text) == "" {
			fmt.Println("error with the login, may be empty")
			return
		} else {
		server_request(login.Text)
		}
	})
	form := container.NewVBox(login, btn)
	sized := container.NewGridWrap(fyne.NewSize(250, form.MinSize().Height), form)
	return container.NewCenter(sized)
}

// func top_bar()
// {
// // nom du joueur
// // vie actuelle
// // scene actuelle
// // nombre de gens dans le serveur
// }

// func mid_top_bar()
// {
// 	// image actuelle de la scene
// 	// inventaire
// }

// func mid_bottom_bar()
// {
// 	// chat
// 	// server log
// }

// func bottom_bar():
// {
// 	// action bottom (look, move, take, drop, talk, attack, status, quest,
// 	// quests, who, group, quit)
// }

// func components():
// {
// // rejoint le tout pour creer l'image 
// }