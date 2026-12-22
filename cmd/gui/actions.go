package main

func connect(name string){
	connect_ask := "CONNECT " + name
	send(connect_ask)
}

func look(){
	send("LOOK")
}

func move(){
	send("MOVE")
}

func take(){
	send("TAKE")
}

func drop(){
	send("DROP")
}

func talk(){
	send("TALK")
}

func attack(){
	send("ATTACK")
}

func status(){
	send("STATUS")
}

func quest(){
	send("QUEST")
}

func quests(){
	send("QUESTS")
}

func who(){
	send("WHO")
}

func group(){
	send("GROUP")
}

func quit(){
	send("QUIT")
	win.Close()
}