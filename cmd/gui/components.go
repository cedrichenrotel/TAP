package main

import (
	"project/TAP/internal/transcripts"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

var room_chat transcripts.ChatRoom
var global_chat transcripts.ChatGlobal
var group_chat transcripts.ChatGroup

// donnee exemple/poubelle
// plus tard sera les donnee
// envoyer par le serveur
var players = "mat"
var health = 100
var location = "forest"
var players_count = 4
var chats = []string{"hello michel", "hi bro"}
var logs = []string{"PUSH", "LOOK", "OK SERVER"}
var img = canvas.NewImageFromFile("test3.jpg")
var inventory = []string{"sword", "key", "socket"}

// affiche la premiere connexion et redirige vers une connection accepter ou non

func first_connection() fyne.CanvasObject {
	login := widget.NewEntry()
	login.SetPlaceHolder("Enter username...")
	btn := widget.NewButton("Connect", func() {
		connect(login.Text)
	})

	form := container.NewVBox(login, btn)
	sized := container.NewGridWrap(fyne.NewSize(250, form.MinSize().Height), form)
	return container.NewCenter(sized)
}

// fonctions qui creer un contour marron au zone demander  (a voir si on garde/ en cours de reflexion)

// func framed(content fyne.CanvasObject) fyne.CanvasObject {
// 	border := canvas.NewRectangle(color.Transparent)

// 	// 2. le style du contour
// 	border.StrokeColor = color.NRGBA{R: 60, G: 40, B: 20, A: 255}
// 	border.StrokeWidth = 2
// 	border.CornerRadius = 8

// 	// 3. superposition : le rectangle AU FOND, le contenu avec une marge PAR-DESSUS
// 	return container.NewStack(border, container.NewPadded(content))
// }

// affiche le login, la vie, la localisation actuelle et le nombre de joueur actuelle

func top_bar(login string, health int, loc string, players_num int) fyne.CanvasObject {
	login_widget := widget.NewLabel(login)
	health_widget := widget.NewLabel(strconv.Itoa(health))
	loc_widget := widget.NewLabel(loc)
	players_num_widget := widget.NewLabel(strconv.Itoa(players_num))

	form := container.NewGridWithColumns(4, login_widget, health_widget, loc_widget, players_num_widget)
	return form
}

// affiche l'image actuelle et l'inventaire

func mid_top(img *canvas.Image, inventory []string) fyne.CanvasObject {
	img.FillMode = canvas.ImageFillCover

	box := container.NewVBox()

	for _, item := range inventory {
		box.Add(widget.NewLabel(item))
	}
	mid_top_box := container.NewHSplit(img, box)
	mid_top_box.Offset = 0.6
	return mid_top_box
}

// affiche le chat et les logss

func mid_bottom(chats []string, logs []string) fyne.CanvasObject {
	chat_text := strings.Join(chats, "\n")
	chat_label := widget.NewLabel(chat_text)
	chat_scroll := container.NewVScroll(chat_label)

	log_text := strings.Join(logs, "\n")
	log_label := widget.NewLabel(log_text)
	log_scroll := container.NewVScroll(log_label)

	return container.NewHSplit(chat_scroll, log_scroll)
}

// affiche les boutons d'actions lies a leurs fonction

func bottom_bar() fyne.CanvasObject {

	look_btn := widget.NewButton("look", look)
	move_btn := widget.NewButton("move", move)
	take_btn := widget.NewButton("take", take)
	drop_btn := widget.NewButton("drop", drop)
	talk_btn := widget.NewButton("talk", talk)
	attack_btn := widget.NewButton("attack", attack)
	status_btn := widget.NewButton("status", status)
	quest_btn := widget.NewButton("quest", quest)
	quests_btn := widget.NewButton("quests", quests)
	who_btn := widget.NewButton("who", who)
	group_btn := widget.NewButton("group", group)
	quit_btn := widget.NewButton("quit", quit)

	action := container.NewGridWithColumns(12, look_btn, move_btn, take_btn, drop_btn,
		talk_btn, attack_btn, status_btn,
		quest_btn, quests_btn, who_btn, group_btn,
		quit_btn)
	return action
}

/*
	Assemble tout les blocs/formats
	(top_bar, mid_top, mid_bottom, bottom_bar)
	pour creer le visuel complet
	de toute les parties dans le logiciel
*/

func components() fyne.CanvasObject {
	top := top_bar(players, health, location, players_count)

	mid_top_components := mid_top(img, inventory)
	mid_bottom_components := mid_bottom(chats, logs)

	mid := container.NewVSplit(mid_top_components, mid_bottom_components)
	mid.Offset = 0.7

	bottom := bottom_bar()

	content := container.NewBorder(top, bottom, nil, nil, mid)
	return content
}

// load de components au global
func load_page() {
	fyne.Do(func() {
		win.SetContent(components())
	})
}

// om bougera ca de place
func NewMessage(from string, text string) transcripts.Message {
	return transcripts.Message{
		From: from,
		Text: text,
	}
}

func SaveAndShowMessage(channel string, msg string, from string) {
	newMsg := NewMessage(from, msg)
	switch {
	case channel == "ROOM":
		room_chat.Messages = append(room_chat.Messages, newMsg)
		// continuner a afficher
	case channel == "GROUP":
		group_chat.Messages = append(global_chat.Messages, newMsg)
		// continuner a afficher
	case channel == "GLOBAL":
		global_chat.Messages = append(global_chat.Messages, newMsg)
		// continuner a afficher
	}
}
