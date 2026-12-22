package transcripts

type Message struct {
	From string
	Text string
	// time
}

type ChatRoom struct {
	Messages []Message
}

type ChatGlobal struct {
	Messages []Message
}

type ChatGroup struct {
	Messages []Message
}

type Logs struct {
	Messages []Message
}
