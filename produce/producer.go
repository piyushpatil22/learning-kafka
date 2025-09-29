package main

import (
	"context"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	opt := []kgo.Opt{
		kgo.SeedBrokers("localhost:9092"),
		kgo.DefaultProduceTopic("my-topic"),
		kgo.ClientID("example-client"),
	}

	client, err := kgo.NewClient(opt...)
	if err != nil {
		panic(err)
	}
	defer client.Close()

	r := &kgo.Record{
		Value: []byte("Hello, Kafka!" + time.Now().String()),
		Topic: "my-topic",
		Timestamp: time.Now(),
	}

	if err := client.ProduceSync(context.Background(), r).FirstErr(); err != nil {
		panic(err)
	}
}
