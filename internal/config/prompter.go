package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Prompter handles interactive prompts
type Prompter struct {
	reader *bufio.Reader
}

// NewPrompter creates a new prompter
func NewPrompter() *Prompter {
	return &Prompter{
		reader: bufio.NewReader(os.Stdin),
	}
}

// Ask prompts the user with a question and returns the answer
func (p *Prompter) Ask(question string, defaultValue string) string {
	if defaultValue != "" {
		fmt.Printf("%s [%s]: ", question, defaultValue)
	} else {
		fmt.Printf("%s: ", question)
	}

	answer, _ := p.reader.ReadString('\n')
	answer = strings.TrimSpace(answer)

	if answer == "" && defaultValue != "" {
		return defaultValue
	}

	return answer
}

// Select prompts the user to select from a list of options
func (p *Prompter) Select(question string, options []string) string {
	fmt.Println(question)
	for i, option := range options {
		fmt.Printf("%d. %s\n", i+1, option)
	}

	for {
		fmt.Print("Select (1-", len(options), "): ")
		answer, _ := p.reader.ReadString('\n')
		answer = strings.TrimSpace(answer)

		for i, option := range options {
			if answer == fmt.Sprintf("%d", i+1) || strings.EqualFold(answer, option) {
				return option
			}
		}

		fmt.Println("Invalid selection. Please try again.")
	}
}

// Confirm asks a yes/no question
func (p *Prompter) Confirm(question string, defaultYes bool) bool {
	var prompt string
	if defaultYes {
		prompt = fmt.Sprintf("%s [Y/n]: ", question)
	} else {
		prompt = fmt.Sprintf("%s [y/N]: ", question)
	}

	fmt.Print(prompt)
	answer, _ := p.reader.ReadString('\n')
	answer = strings.ToLower(strings.TrimSpace(answer))

	if answer == "" {
		return defaultYes
	}

	return answer == "y" || answer == "yes"
}

// Input prompts the user for text input with a default value
func (p *Prompter) Input(question string, defaultValue string) string {
	return p.Ask(question, defaultValue)
}
