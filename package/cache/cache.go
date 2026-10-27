package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type Cache struct {
	Client *redis.Client
	Config *Config
}

type Config struct {
	URL string
	TTL time.Duration
}

type SessionMetadata struct {
	UserID string
}

func New(cfg *Config) (*Cache, error) {
	opt, err := redis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("error occurred when trying to parse url to valkey")
	}

	client := redis.NewClient(opt)

	return &Cache{Client: client, Config: cfg}, nil
}

func (r *Cache) CreateSession(ctx context.Context, metadata *SessionMetadata) (*string, error) {
	sid := uuid.NewString()

	bytes, err := json.Marshal(metadata)
	if err != nil {
		return nil, err
	}

	if err := r.Client.Set(ctx, sid, bytes, r.Config.TTL).Err(); err != nil {
		return nil, err
	}

	return &sid, nil
}

func (r *Cache) GetSession(ctx context.Context, sid string) (*SessionMetadata, error) {
	cmd := r.Client.GetEx(ctx, sid, r.Config.TTL)

	if err := cmd.Err(); err != nil {
		return nil, err
	}

	bytes, err := cmd.Bytes()
	if err != nil {
		return nil, err
	}

	var meta SessionMetadata
	if err := json.Unmarshal(bytes, &meta); err != nil {
		return nil, err
	}

	return &meta, nil
}
