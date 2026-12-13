package main

import (
	"flag"
	"log"
	"os"

	"github.com/openai/openai-go/v3"
)

const DefaultModel = "anthropic/claude-haiku-4.5"

func main() {
	var prompt string
	var model string
	flag.StringVar(&prompt, "p", "", "Prompt to send to LLM")
	flag.StringVar(&model, "m", DefaultModel, "Model to use")
	flag.Parse()

	if prompt == "" {
		panic("Prompt must not be empty")
	}

	apiKey := os.Getenv("OPENROUTER_API_KEY")
	baseUrl := os.Getenv("OPENROUTER_BASE_URL")
	if baseUrl == "" {
		baseUrl = "https://openrouter.ai/api/v1"
	}

	if apiKey == "" {
		panic("Env variable OPENROUTER_API_KEY not found")
	}
	llmCaller := NewLlmCaller(apiKey, baseUrl, model)

	skills, err := ParseSkills()
	if err != nil {
		log.Fatal(err)
	}

	tools := make([]openai.ChatCompletionToolUnionParam, 0)
	functions := InitFunctions(skills, llmCaller)
	for _, tool := range functions {
		tools = append(tools, asToolParam(tool))
	}

	skillPrompt := BuildSkillPrompt(skills)
	expandedPrompt := TransformPrompt(skills, prompt)

	agent := NewAgent(llmCaller, functions, skillPrompt, expandedPrompt)

	agent.RunLoop()
}
