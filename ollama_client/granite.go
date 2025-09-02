package granite

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"

	"github.com/ollama/ollama/api"
)

var (
	FALSE = false
	TRUE  = true
)

func AskMe(question string) {

	ctx := context.Background()
	var ollamaRawUrl string
	if ollamaRawUrl = os.Getenv("OLLAMA_HOST"); ollamaRawUrl == "" {
		ollamaRawUrl = "http://localhost:11434"
	}

	url, _ := url.Parse(ollamaRawUrl)

	client := api.NewClient(url, http.DefaultClient)

	schema := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"nutritional_value": map[string]any{
				"type": "string",
			},
			"sanitary_quality": map[string]any{
				"type": "string",
			},
			"freshness_and_preservation": map[string]any{
				"type": "string",
			},
			"taste_and_texture": map[string]any{
				"type": "string",
			},
		},
		"required": []string{"nutritional_value", "sanitary_quality", "freshness_and_preservation", "taste_and_texture"},
	}

	jsonModel, err := json.Marshal(schema)
	if err != nil {
		log.Fatalln("😡", err)
	}

	messages := []api.Message{
		{Role: "user", Content: question},
	}

	req := &api.ChatRequest{
		Model:    "granite3-moe:1b",
		Messages: messages,
		Options: map[string]interface{}{
			"temperature":   0.0,
			"repeat_last_n": 2,
		},
		Stream: &FALSE,
		Format: json.RawMessage(jsonModel),
	}

	answer := ""
	err = client.Chat(ctx, req, func(resp api.ChatResponse) error {
		answer = resp.Message.Content
		return nil
	})

	if err != nil {
		log.Fatalln("😡", err)
	}
	fmt.Println(answer)
	fmt.Println()
}
