package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	TopicMovie = "outbox.event.movie"
)

type Kafka struct {
	client *kgo.Client
	Config *Config
}

type Config struct {
	Hosts  []string
	Topics []string
	Group  string
}

func New(cfg *Config) (*Kafka, error) {
	var k Kafka

	k.Config = cfg

	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Hosts...),
		kgo.ConsumerGroup(cfg.Group),
		kgo.ConsumeTopics(cfg.Topics...),
	)
	if err != nil {
		return nil, err
	}

	k.client = client

	return &k, nil
}

func Consume[T any](ctx context.Context, kafka *Kafka) (<-chan T, <-chan error) {
	resChannel := make(chan T)
	errChannel := make(chan error)

	go func() {
		defer kafka.client.Close()
		defer close(resChannel)
		defer close(errChannel)
		fetch(ctx, kafka, resChannel, errChannel)
	}()

	return resChannel, errChannel
}

func fetch[T any](ctx context.Context, kafka *Kafka, responseChannel chan<- T, errorChannel chan<- error) {
	for {
		fetches := kafka.client.PollFetches(ctx)
		if fetches.IsClientClosed() || ctx.Err() != nil {
			return
		}

		fetches.EachError(func(topic string, partition int32, err error) {
			select {
			case errorChannel <- fmt.Errorf("poll %s/%d: %w", topic, partition, err):
			case <-ctx.Done():
			}
		})

		for _, r := range fetches.Records() {
			data, err := decode[T](r.Value)
			if err != nil {
				select {
				case errorChannel <- fmt.Errorf("failed to poll for fetches: %v", err):
				case <-ctx.Done():
					return
				}
				continue
			}

			select {
			case responseChannel <- data:
			case <-ctx.Done():
				return
			}

		}
	}
}

func decode[T any](value []byte) (T, error) {
	var envelope struct {
		Schema  json.RawMessage `json:"schema"`
		Payload string
	}
	var data T

	if err := json.Unmarshal(value, &envelope); err != nil {
		return data, err
	}

	if err := json.Unmarshal([]byte(envelope.Payload), &data); err != nil {
		return data, err
	}

	return data, nil
}
