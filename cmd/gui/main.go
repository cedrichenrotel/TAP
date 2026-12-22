package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"log"
)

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

	win.SetCloseIntercept(quit)

	win.ShowAndRun()
}
