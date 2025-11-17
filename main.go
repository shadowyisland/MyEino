package main

import (
	"context"
	"fmt"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
	"log"
	"os"
	"strconv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	ctx := context.Background()
	InitClient()
	embedder := NewArkEmbedder(ctx)
	indexer := NewArkIndexer(ctx, embedder)
	//retriever := NewArkRetriever(ctx, embedder)
	splitter := NewTrans(ctx)
	//
	content, err := os.OpenFile("./document.md", os.O_CREATE|os.O_RDWR, 0755)
	if err != nil {
		log.Fatal(err)
	}
	defer content.Close()
	bs, err := os.ReadFile("./document.md")
	if err != nil {
		log.Fatal(err)
	}
	docs := []*schema.Document{
		{
			ID:      "doc1",
			Content: string(bs),
		},
	}
	//
	results, err := splitter.Transform(ctx, docs)
	for i, doc := range results {
		doc.ID = doc.ID + "_" + strconv.Itoa(i)
		println(doc.ID)
	}
	if err != nil {
		log.Fatal(err)
	}
	//
	ids, err := indexer.Store(ctx, results)
	fmt.Println(ids)

}
