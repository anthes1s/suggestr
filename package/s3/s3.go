package s3

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type S3 struct {
	Client *s3.Client
	Config *Config
}

type Config struct {
	URL       string
	Region    string
	AccessKey string
	SecretKey string
}

func New(ctx context.Context, cfg *Config) (*S3, error) {
	c, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(cfg.Region),
		config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(
				cfg.AccessKey,
				cfg.SecretKey,
				"",
			),
		),
	)
	if err != nil {
		return nil, err
	}

	client := s3.NewFromConfig(c, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String(cfg.URL)
	})

	return &S3{
		Client: client,
		Config: cfg,
	}, nil
}

func (c *S3) Ping(ctx context.Context) error {
	_, err := c.Client.ListBuckets(ctx, &s3.ListBucketsInput{})

	return err
}
