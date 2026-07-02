package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"strings"

	"github.com/joho/godotenv"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/shared"
)

const (
	LLMApiKey  = "OPENAI_API_KEY"
	LLMBaseUrl = "OPENAI_BASE_URL"
)
const (
	ChatModelDeepseekFlash shared.ChatModel = "deepseek-v4-flash"
	ChatModelDeepseekPro   shared.ChatModel = "deepseek-v4-pro"
)

func main() {
	_ = godotenv.Load()
	ctx := context.Background()
	apiKey := os.Getenv(LLMApiKey)
	if apiKey == "" {
		slog.ErrorContext(ctx, "load apikey failed")
		os.Exit(1)
	}
	baseUrl := os.Getenv(LLMBaseUrl)
	if baseUrl == "" {
		slog.ErrorContext(ctx, "load baseurl failed")
		os.Exit(1)
	}
	client := openai.NewClient(
		option.WithAPIKey(apiKey),
		option.WithBaseURL(baseUrl),
	)
	tools := []openai.ChatCompletionToolUnionParam{
		openai.ChatCompletionFunctionTool(
			shared.FunctionDefinitionParam{
				Name:        "bash",
				Strict:      param.NewOpt(true),
				Description: param.NewOpt("run bash command"),
				Parameters: shared.FunctionParameters{
					"type": "object",
					"properties": map[string]any{
						"command": map[string]any{
							"type":        "string",
							"description": "bash command",
						},
					},
					"required": []string{"command"},
				},
			},
		),
	}
	msgs := []openai.ChatCompletionMessageParamUnion{
		openai.SystemMessage("You are a helpful assistant"),
		openai.UserMessage("当前目录下有哪些文件？"),
	}
	for {
		chatCompletion, err := client.Chat.Completions.New(context.TODO(), openai.ChatCompletionNewParams{
			Messages: msgs,
			Tools:    tools,
			Model:    ChatModelDeepseekFlash,
		})
		if err != nil {
			panic(err)
		}
		msg := chatCompletion.Choices[0].Message
		if len(msg.ToolCalls) == 0 {
			println(msg.Content)
			return
		}
		msgs = append(msgs, msg.ToParam())
		for _, tool := range msg.ToolCalls {
			switch tool.Function.Name {
			case "bash":
				slog.InfoContext(ctx, "call `bash` tool", slog.String("args", tool.Function.Arguments))
				args := map[string]string{}
				if err := json.Unmarshal([]byte(tool.Function.Arguments), &args); err != nil {
					slog.ErrorContext(ctx, "parse tool call arguments failed", slog.String("args", tool.Function.Arguments))
					return
				}
				command := strings.Split(args["command"], " ")
				cmd := exec.Command(command[0], command[1:]...)
				output, err := cmd.CombinedOutput()
				if err != nil {
					slog.ErrorContext(ctx, "execute command failed", slog.Any("command", command))
					return
				}
				slog.InfoContext(ctx, "call `bash` tool", slog.String("result", string(output[:100])))
				toolResult := openai.ToolMessage(string(output), tool.ID)
				msgs = append(msgs, toolResult)
			}
		}
	}

}
