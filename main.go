package main

import (
	client "ai_respond_with_json/ollama_client"
)

func main() {

	question := "Tell me about Carrot"

	client.AskMe(question)
}
