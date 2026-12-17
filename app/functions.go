package main

import (
	"log"
	"os"
	"os/exec"

	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"
)

const TypeString = "string"
const TypeInt = "integer"

type FuncParam struct {
	Name        string
	Type        string
	Description string
	Required    bool
	Enum        []string
	Minimum     *int
}

type Function struct {
	Name        string
	Description string
	Params      []FuncParam
	Function    func(params map[string]any) string
}

const FilePathParam = "file_path"
const FilePathLspParam = "filePath"
const ContentsParam = "content"

var ReadFunction = Function{
	Name:        "Read",
	Description: "Read and return the contents of a file",
	Params: []FuncParam{
		{Name: FilePathParam, Type: TypeString, Description: "The path to the file to read", Required: true},
	},
	Function: doRead,
}

var WriteFunction = Function{
	Name:        "Write",
	Description: "Write the contents to a file",
	Params: []FuncParam{
		{Name: FilePathParam, Type: TypeString, Description: "The path of the file to write to", Required: true},
		{Name: "content", Type: TypeString, Description: "The content to write to the file", Required: true},
	},
	Function: doWrite,
}

var BashFunction = Function{
	Name:        "Bash",
	Description: "Execute a shell command",
	Params: []FuncParam{
		{Name: "command", Type: TypeString, Description: "The command to execute", Required: true},
	},
	Function: doBash,
}

var minimumOne = 1

func initLspFunction() Function {
	lspClient, err := LSPClientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}

	return Function{
		Name:        "LSP",
		Description: "Returns the file, line, and character where a symbol is defined.",
		Params: []FuncParam{
			{Name: "operation", Type: TypeString, Description: "", Required: true, Enum: []string{"goToDefinition"}},
			{
				Name:        FilePathLspParam,
				Type:        TypeString,
				Description: "Absolute path, or a path relative to the agent's current working directory.",
				Required:    true,
			},
			{
				Name:        "line",
				Type:        TypeInt,
				Description: "1-based line number of the symbol.",
				Required:    true,
				Minimum:     &minimumOne,
			},
			{
				Name:        "character",
				Type:        TypeInt,
				Description: "1-based character offset in UTF-16 code units (same as character count for ASCII).",
				Required:    true,
				Minimum:     &minimumOne,
			},
		},
		Function: func(params map[string]any) string {
			operation := params["operation"].(string)
			filePath := params[FilePathLspParam].(string)
			line := int(params["line"].(float64))
			character := int(params["character"].(float64))
			return LspFunction(lspClient, operation, filePath, line, character)
		},
	}
}

func makeSkillFunction(skills []Skill, llmCaller *LlmCaller, functions []Function) Function {
	return Function{
		Name:        "Skill",
		Description: "Execute a skill",
		Params: []FuncParam{
			{Name: "name", Type: TypeString, Description: "The name of the skill to use", Required: true},
			{Name: "args", Type: TypeString, Description: "Optional arguments for the skill", Required: false},
		},
		Function: func(params map[string]any) string {
			return doSkill(params, skills, llmCaller, functions)
		},
	}
}

func InitFunctions(skills []Skill, llmCaller *LlmCaller) []Function {
	functions := []Function{ReadFunction, WriteFunction, BashFunction, initLspFunction()}
	functions = append(functions, makeSkillFunction(skills, llmCaller, functions))
	return functions
}

func doRead(params map[string]any) string {
	filePath := params[FilePathParam].(string)
	contents, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	return string(contents)
}

func doWrite(params map[string]any) string {
	filePath := params[FilePathParam].(string)
	contents := params[ContentsParam].(string)
	err := os.WriteFile(filePath, []byte(contents), 0644)
	if err != nil {
		panic(err)
	}
	return "File written successfully"
}

func doBash(params map[string]any) string {
	command := params["command"].(string)
	output, err := exec.Command("bash", "-c", command).CombinedOutput()
	if err != nil {
		panic(err)
	}
	return string(output)
}

func doSkill(params map[string]any, skills []Skill, llmCaller *LlmCaller, functions []Function) string {
	name := params["name"].(string)

	var skill *Skill
	for _, s := range skills {
		if s.Name == name {
			skill = &s
			break
		}
	}
	if skill == nil {
		return "Skill not found"
	}

	if skill.ForkContext {
		userPrompts := []string{skill.Content}
		agent := NewAgent(llmCaller, functions, "", userPrompts)
		result := agent.RunLoop()
		return result
	} else {
		skillCommand := "/" + name
		result := TransformPrompt(skills, skillCommand)
		if len(result) == 0 {
			return "Skill not found"
		}
		return result[0]
	}
}

func asToolParam(f Function) openai.ChatCompletionToolUnionParam {
	requiredParams := make([]string, 0)
	properties := make(map[string]any)
	for _, p := range f.Params {
		if p.Required {
			requiredParams = append(requiredParams, p.Name)
		}
		paramProps := map[string]any{
			"type":        p.Type,
			"description": p.Description,
		}
		if len(p.Enum) > 0 {
			paramProps["enum"] = p.Enum
		}
		if p.Minimum != nil {
			paramProps["minimum"] = *p.Minimum
		}
		properties[p.Name] = paramProps
	}
	return openai.ChatCompletionToolUnionParam{
		OfFunction: &openai.ChatCompletionFunctionToolParam{
			Function: shared.FunctionDefinitionParam{
				Name:        f.Name,
				Description: param.NewOpt(f.Description),
				Parameters: shared.FunctionParameters{
					"type":       "object",
					"required":   requiredParams,
					"properties": properties,
				},
			},
		},
	}
}

func mustFindFunctionByName(name string, functions []Function) Function {
	for _, f := range functions {
		if f.Name == name {
			return f
		}
	}
	panic("function not found")
}
