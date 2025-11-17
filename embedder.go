package main

import (
	"context"
	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"log"
	"os"
)

func NewArkEmbedder(ctx context.Context) *ark.Embedder {
	embedder, err := ark.NewEmbedder(ctx, &ark.EmbeddingConfig{
		APIKey: os.Getenv("API_KEY"),
		Model:  os.Getenv("MODEL"),
	})
	if err != nil {
		log.Fatalf("Failed to create embedder: %v", err)
	}
	return embedder
}
