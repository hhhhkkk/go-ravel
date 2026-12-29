package customtools

import (
	"fmt"
	"os"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/shared"
)

// ReadToolName 只能包含 a-zA-Z0-9_-。
const ReadToolName = "read_local_file"

func Read(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Sprintf("读取文件失败: [%s]", err.Error())
	}
	return string(b)
}

func ReadTool() openai.ChatCompletionToolUnionParam {
	return openai.ChatCompletionToolUnionParam{
		OfFunction: &openai.ChatCompletionFunctionToolParam{
			Type: "function",
			Function: shared.FunctionDefinitionParam{
				Name:        ReadToolName,
				Description: openai.String("通过给定本地文件相对路径, 读取文件内容"),
				Strict:      openai.Bool(false),
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"path": map[string]string{
							"type": "string",
						},
					},
					"required": []string{"path"},
				},
			},
		},
	}
}
