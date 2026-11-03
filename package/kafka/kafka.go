package kafka

import "github.com/twmb/franz-go/pkg/kgo"

type Kafka struct {
	Client *kgo.Client
	Config *Config
}

type Config struct {
	Hosts         []string
	ConsumeTopics []string
	ConsumerGroup string
}

func New(cfg *Config) (*Kafka, error) {
	var k Kafka

	k.Config = cfg

	client, err := kgo.NewClient(
		kgo.SeedBrokers(cfg.Hosts...),
		kgo.ConsumerGroup(cfg.ConsumerGroup),
		kgo.ConsumeTopics(cfg.ConsumeTopics...),
	)
	if err != nil {
		return nil, err
	}

	k.Client = client

	return &k, nil
}
