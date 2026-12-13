package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
)

type Agent struct {
	llmCaller *LlmCaller
	functions []Function
	tools     []openai.ChatCompletionToolUnionParam
	messages  []openai.ChatCompletionMessageParamUnion
}

func NewAgent(
	llmCaller *LlmCaller,
	functions []Function,
	systemPrompt string,
	userMessages []string,
) *Agent {
	tools := []openai.ChatCompletionToolUnionParam{}
	for _, tool := range functions {
		tools = append(tools, asToolParam(tool))
	}

	messages := []openai.ChatCompletionMessageParamUnion{
		{
			OfSystem: &openai.ChatCompletionSystemMessageParam{
				Content: openai.ChatCompletionSystemMessageParamContentUnion{
					OfString: openai.String(systemPrompt),
				},
			},
		},
	}

	for _, message := range userMessages {
		messages = append(messages, openai.ChatCompletionMessageParamUnion{
			OfUser: &openai.ChatCompletionUserMessageParam{
				Content: openai.ChatCompletionUserMessageParamContentUnion{
					OfString: openai.String(message),
				},
			},
		})
	}

	fmt.Fprintln(os.Stderr, "Initial message")
	logJson(messages)
	return &Agent{llmCaller: llmCaller, functions: functions, tools: tools, messages: messages}
}

func (a *Agent) RunLoop() string {
	for {
		resp, err := a.llmCaller.Call(a.messages, a.tools)
		if err != nil {
			log.Fatal(err)
		}

		if len(resp.Choices) == 0 {
			panic("No choices in response")
		}

		resp_message := resp.Choices[0].Message
		fmt.Fprintln(os.Stderr, "LLM response")
		logJson(resp_message)

		toolCallMessage := responseToAssistantMessage(resp_message)
		a.messages = append(a.messages, toolCallMessage)
		fmt.Fprintln(os.Stderr, "Last message")
		logJson(toolCallMessage)

		is_no_tool_calls := len(resp_message.ToolCalls) == 0
		if is_no_tool_calls {
			content := resp_message.Content
			fmt.Println(string(content))
			fmt.Fprintln(os.Stderr, "Finished")
			return content
		} else {
			toolCall := resp.Choices[0].Message.ToolCalls[0]
			a.invokeTool(toolCall)
		}
	}
}

func (a *Agent) invokeTool(toolCall openai.ChatCompletionMessageToolCallUnion) {
	fmt.Fprintf(os.Stderr, "Tool call: %v\n", toolCall)
	fmt.Fprintf(os.Stderr, "Tool call ID: %v\n", toolCall.ID)
	fmt.Fprintf(os.Stderr, "Tool call function: %v\n", toolCall.Function.Name)
	fmt.Fprintf(os.Stderr, "functions: %v\n", a.functions)
	function := mustFindFunctionByName(toolCall.Function.Name, a.functions)
	args := toolCall.Function.Arguments

	var params map[string]any
	err := json.Unmarshal([]byte(args), &params)
	if err != nil {
		log.Fatal(err)
	}

	result := function.Function(params)

	toolMessage := openai.ChatCompletionMessageParamUnion{
		OfTool: &openai.ChatCompletionToolMessageParam{
			ToolCallID: toolCall.ID,
			Content: openai.ChatCompletionToolMessageParamContentUnion{
				OfString: openai.String(result),
			},
		},
	}
	a.messages = append(a.messages, toolMessage)
	fmt.Fprintln(os.Stderr, "Last message")
	logJson(toolMessage)
}

func transformToolCalls(toolCalls []openai.ChatCompletionMessageToolCallUnion) []openai.ChatCompletionMessageToolCallUnionParam {
	var tools []openai.ChatCompletionMessageToolCallUnionParam
	for _, toolCall := range toolCalls {
		tools = append(tools, openai.ChatCompletionMessageToolCallUnionParam{
			OfFunction: &openai.ChatCompletionMessageFunctionToolCallParam{
				ID: toolCall.ID,
				Function: openai.ChatCompletionMessageFunctionToolCallFunctionParam{
					Name:      toolCall.Function.Name,
					Arguments: toolCall.Function.Arguments,
				},
			},
		})
	}
	return tools
}

func responseToAssistantMessage(response openai.ChatCompletionMessage) openai.ChatCompletionMessageParamUnion {
	toolCalls := transformToolCalls(response.ToolCalls)

	return openai.ChatCompletionMessageParamUnion{
		OfAssistant: &openai.ChatCompletionAssistantMessageParam{
			Content: openai.ChatCompletionAssistantMessageParamContentUnion{
				OfString: param.NewOpt(response.Content),
			},
			ToolCalls: toolCalls,
		},
	}
}
