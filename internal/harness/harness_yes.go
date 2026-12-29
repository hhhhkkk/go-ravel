package harness

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	customtools "github.com/hhhhkkk/goravel/internal/harness/custom_tools"
	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
)

func HarnessYes(ctx context.Context) error {
	contextConfig := ctx.Value("config")

	// openai 的缓存策略是用 previous_response_id， 在服务端保存会话的
	// ds 是前缀缓存，无法通过 previous_response_id 模式实现，只能用  completion 实现
	config, ok := contextConfig.(*HarnessConfig)
	if !ok {
		return errors.New("ctx no config value.")
	}

	questions := []string{User_Question4}
	client := openai.NewClient(option.WithAPIKey(config.Key), option.WithBaseURL(config.Host))

	messages := []openai.ChatCompletionMessageParamUnion{}

	for _, q := range questions {
		fmt.Printf("开始问题[%s]: \n", q)
		messages = append(messages, openai.UserMessage(q))
		for i := range config.MaxLoop {
			fmt.Printf("问题[%s] 第 [%d] 轮: \n", q, i+1)
			resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
				Model:    config.ModelName, // 或 deepseek-reasoner 等
				Messages: messages,
				Tools:    tools,
			})
			if err != nil {
				return err
			}
			if len(resp.Choices) == 0 {
				return fmt.Errorf("问题[%s] 第 [%d] 轮没有返回 choices", q, i+1)
			}

			msg := resp.Choices[0].Message
			fmt.Printf("轮次[%d], 问题[%s]， 回答[%s]\n", i+1, q, msg.Content)
			fmt.Printf("--------append--------\n")
			messages = append(messages, assistantMessageParam(msg))

			if len(msg.ToolCalls) == 0 {
				fmt.Printf("结束轮次[%d], 问题[%s]， 回答[%s]\n", i+1, q, msg.Content)
				break
			}

			for _, t := range msg.ToolCalls {
				messages = append(messages, openai.ToolMessage(execToolCall(t), t.ID))
			}
		}
	}
	return nil
}

// assistantMessageParam 转换 assistant 消息, 并回传 DeepSeek thinking 模式要求的 reasoning_content。
func assistantMessageParam(msg openai.ChatCompletionMessage) openai.ChatCompletionMessageParamUnion {
	p := msg.ToAssistantMessageParam()
	if raw := msg.JSON.ExtraFields["reasoning_content"].Raw(); raw != "" {
		var reasoning *string
		if err := json.Unmarshal([]byte(raw), &reasoning); err == nil && reasoning != nil {
			p.SetExtraFields(map[string]any{"reasoning_content": *reasoning})
		}
	}
	return openai.ChatCompletionMessageParamUnion{OfAssistant: &p}
}

func execToolCall(t openai.ChatCompletionMessageToolCallUnion) string {
	if t.Function.Name != customtools.ReadToolName {
		return fmt.Sprintf("未知工具: [%s]", t.Function.Name)
	}
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal([]byte(t.Function.Arguments), &args); err != nil {
		return fmt.Sprintf("参数解析失败: [%s]", err.Error())
	}
	return customtools.Read(args.Path)
}
