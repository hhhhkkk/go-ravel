package harness

import (
	"context"
	"errors"
	"fmt"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"
)

func singleResponse(ctx context.Context) error {
	contextConfig := ctx.Value("config")

	config, ok := contextConfig.(*HarnessConfig)
	if !ok {
		return errors.New("ctx no config value.")
	}

	client := openai.NewClient(option.WithAPIKey(config.Key), option.WithBaseURL(config.Host))
	response, err := client.Responses.New(ctx, responses.ResponseNewParams{
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String(User_Question)},
		Model: config.ModelName,
	})
	if err != nil {
		return err
	}

	fmt.Println(response.OutputText())
	return nil
}

func multiTrun(ctx context.Context) error {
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

	for k, q := range questions {
		fmt.Printf("开始： 轮次[%d], 问题[%s]: \n", k, q)
		messages = append(messages, openai.UserMessage(q))
		resp, err := client.Chat.Completions.New(ctx, openai.ChatCompletionNewParams{
			Model:    "deepseek-chat", // 或 deepseek-reasoner 等
			Messages: messages,
		})
		if err != nil {
			return err
		}

		fmt.Printf("结束轮次[%d], 问题[%s]， 回答[%s]\n", k, q, resp.Choices[0].Message.Content)
		fmt.Printf("--------append--------\n")
		messages = append(messages, resp.Choices[0].Message.ToParam())
	}

	return nil
}
