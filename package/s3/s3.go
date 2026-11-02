package s3

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/google/uuid"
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
	Buckets   []Bucket
}

type Bucket struct {
	Name   string
	Public bool
}

var (
	ErrBucketAlreadyOwnedByYou = "BucketAlreadyOwnedByYou"
	ErrBucketAlreadyExists     = "BucketAlreadyExists"
)

func New(ctx context.Context, cfg *Config) (*S3, error) {
	var s S3

	s.Config = cfg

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
	s.Client = client

	if err := s.assertBuckets(ctx, cfg.Buckets); err != nil {
		return nil, err
	}

	return &s, nil
}

func (c *S3) Ping(ctx context.Context) error {
	_, err := c.Client.ListBuckets(ctx, &s3.ListBucketsInput{})

	return err
}

func (c *S3) UploadAvatar(ctx context.Context, reader io.Reader) (string, error) {
	if reader == nil {
		return "", nil
	}

	bucket := "avatars"
	key := uuid.NewString()

	baseURL := c.Config.URL
	if os.Getenv("GIN_MODE") == "debug" {
		baseURL = "http://localhost:9000"
	}

	_, err := c.Client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
		Body:   reader,
	})
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/%s/%s", baseURL, bucket, key)

	return url, nil
}

func (c *S3) disablePublicAccessBlock(ctx context.Context, bucket string) error {
	_, err := c.Client.PutPublicAccessBlock(ctx, &s3.PutPublicAccessBlockInput{
		Bucket: aws.String(bucket),
		PublicAccessBlockConfiguration: &types.PublicAccessBlockConfiguration{
			BlockPublicAcls:       aws.Bool(false),
			BlockPublicPolicy:     aws.Bool(false),
			IgnorePublicAcls:      aws.Bool(false),
			RestrictPublicBuckets: aws.Bool(false),
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (c *S3) applyPublicReadBucketPolicy(ctx context.Context, bucket string) error {
	policy := fmt.Sprintf(`{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": [
          "*"
        ]
      },
      "Action": [
        "s3:GetObject",
        "s3:GetObjectTagging",
        "s3:ListBucket",
        "s3:GetBucketLocation"
      ],
      "Resource": [
        "arn:aws:s3:::%s/*"
      ]
    },
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": [
          "arn:aws:iam::*:root"
        ]
      },
      "Action": [
        "s3:PutObject",
        "s3:DeleteObject",
        "s3:PutObjectTagging",
        "s3:DeleteObjectTagging"
      ],
      "Resource": [
        "arn:aws:s3:::%s/*"
      ]
    }
  ]
}`, bucket, bucket)

	_, err := c.Client.PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{
		Bucket: aws.String(bucket),
		Policy: aws.String(policy),
	})
	if err != nil {
		return err
	}

	return nil
}

func (c *S3) assertBuckets(ctx context.Context, buckets []Bucket) error {
	for _, v := range buckets {
		if err := c.createBucket(ctx, v.Name, v.Public); err != nil {
			return err
		}
	}

	return nil
}

func (c *S3) createBucket(ctx context.Context, name string, public bool) error {
	_, err := c.Client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(name),
	})
	if err != nil {
		err = handleBucketAlreadyExistsError(err)
		return err
	}

	if public {
		if err := c.disablePublicAccessBlock(ctx, name); err != nil {
			return err
		}

		if err := c.applyPublicReadBucketPolicy(ctx, name); err != nil {
			return err
		}
	}

	return nil
}

func handleBucketAlreadyExistsError(err error) error {
	if apiErr, ok := errors.AsType[smithy.APIError](err); ok {
		code := apiErr.ErrorCode()

		if code == ErrBucketAlreadyExists {
			return nil
		}

		if code == ErrBucketAlreadyOwnedByYou {
			return nil
		}
	}

	return err
}
