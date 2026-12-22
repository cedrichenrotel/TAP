package main

import (
	"fmt"
)

func connect(name string){
	connect_ask := "CONNECT " + name
	send(connect_ask)
}

func look(){
	fmt.Println("look")
	send("LOOK")
}

func move(){
	fmt.Println("move")
	send("MOVE")
}

func take(){
	fmt.Println("take")
	send("TAKE")
}

func drop(){
	fmt.Println("drop")
	send("DROP")
}

func talk(){
	fmt.Println("talk")
	send("TALK")
}

func attack(){
	fmt.Println("attack")
	send("ATTACK")
}

func status(){
	fmt.Println("status")
	send("STATUS")
}

func quest(){
	fmt.Println("quest")
	send("QUEST")
}

func quests(){
	fmt.Println("quests")
	send("QUESTS")
}

func who(){
	fmt.Println("who")
	send("WHO")
}

func group(){
	fmt.Println("group")
	send("GROUP")
}

func quit(){
	fmt.Println("quit")
	send("QUIT")
	// fermer longlet et pareil quand je ferme longlet la petite croix send quit
}