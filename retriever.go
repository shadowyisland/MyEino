package main

import (
	"context"
	"github.com/cloudwego/eino-ext/components/embedding/ark"
	"github.com/cloudwego/eino-ext/components/retriever/milvus"
	"log"
)

func NewArkRetriever(ctx context.Context, embedder *ark.Embedder) *milvus.Retriever {
	retriever, err := milvus.NewRetriever(ctx, &milvus.RetrieverConfig{
		Client:      MilvusCli,
		Collection:  "MyCollect",
		VectorField: "vector",
		OutputFields: []string{
			"id",
			"content",
			"metadata",
		},
		TopK:      2,
		Embedding: embedder,
	})
	if err != nil {
		log.Fatal(err)
	}
	return retriever
}
