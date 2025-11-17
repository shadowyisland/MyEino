package main

import (
	"context"
	"github.com/cloudwego/eino-ext/components/model/ark"
	"os"
)

func NewArkModel(ctx context.Context, model *ark.ChatModel) *ark.ChatModel {
	model, err := ark.NewChatModel(ctx, &ark.ChatModelConfig{
		APIKey: os.Getenv("ARK_API_KEY"),
		Model:  os.Getenv("MODEL"),
	})
	if err != nil {
		panic(err)
	}
	return model
}
