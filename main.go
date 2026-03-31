package main

import (
	"bufio"
	"context"
	"fmt"
	"os"

	"github.com/anthropics/anthropic-sdk-go"
)

type Agent struct {
	client         *anthropic.Client
	getUserMessage func() (string, bool)
}

func main() {
	client := anthropic.NewClient()

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter a message: ")
	getUserMessage := func() (string, bool) {
		if !scanner.Scan() {
			return "", false
		}
		return scanner.Text(), true
	}

	agent := NewAgent(&client, getUserMessage)
	err := agent.Run(context.TODO())
	if err != nil {
		fmt.Printf("Error: %s\n", err.Error())
	}
}

func NewAgent(client *anthropic.Client, getUserMessage func() (string, bool)) *Agent {
	return &Agent{
		client:         client,
		getUserMessage: getUserMessage,
	}
}

func (a *Agent) Run(ctx context.Context) error {
	conversation := []anthropic.MessageParam{}

	fmt.Println("Type your messages below (Ctrl+C to exit).")

	for {
		// fmt.Print("You:")
		fmt.Print("\x1b[94mYou\x1b[0m: ")
		userInput, ok := a.getUserMessage()
		if !ok {
			fmt.Println("\nNo message entered. Exiting.")
			break
		}

		userMessage := anthropic.NewUserMessage(anthropic.NewTextBlock(userInput))
		conversation = append(conversation, userMessage)

		message, err := a.runInference(ctx, conversation)
		if err != nil {
			return err
		}
		if message == nil {
			fmt.Println("No response from the agent. Check your API key and network connection.")
			continue
		}
		conversation = append(conversation, message.ToParam())

		for _, context := range message.Content {
			switch context.Type {
			case "text":
				// fmt.Printf("Agent: %s\n", context.Text)
				fmt.Printf("\x1b[92mAgent\x1b[0m: %s\n", context.Text)
			}
		}
	}

	return nil
}

func (a *Agent) runInference(ctx context.Context, conversation []anthropic.MessageParam) (*anthropic.Message, error) {
	var message *anthropic.Message
	return message, nil

	// message, err := a.client.Message.New(ctx, anthropic.MessageNewParams{
	// 	Model:     anthropic.ModelClaudeSonnet4_6,
	// 	// Model:     anthropic.ModelClaudeOpus4_6,
	// 	MaxTokens: int64(1024), // Doc: 3.7's output limit 128k tokens
	// 	Messages:  conversation,
	// })
	// return message, err
}
