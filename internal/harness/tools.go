package harness

import (
	customtools "github.com/hhhhkkk/goravel/internal/harness/custom_tools"
	"github.com/openai/openai-go/v4"
)

var tools = []openai.ChatCompletionToolUnionParam{
	customtools.ReadTool(),
}
