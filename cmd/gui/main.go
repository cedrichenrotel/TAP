package main

import (
	// "image/color"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"log"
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

var win fyne.Window

func main() {
	a := app.New()
	a.Settings().SetTheme(&monTheme{})
	win = a.NewWindow("2TAP")
	win.Resize(fyne.NewSize(1500, 800))
	win.SetContent(first_connection())
	err := connectServer("localhost:4242")
	if err != nil {
			log.Fatal(err)
	}
	defer conn.Close()  
	go readLoop()

	win.ShowAndRun()
}
