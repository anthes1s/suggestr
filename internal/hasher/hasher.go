package hasher

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"log"
	"math"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	algorithm        = "argon2id"
	pattern          = "$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s"
	separator        = "$"
	componentsLength = 6
	defaultLength    = 32
	defaultThreads   = 4
	defaultMemory    = 64 * 1024
	defaultTime      = 1
)

type Config struct {
	Time    uint32
	Memory  uint32
	Length  uint32
	Threads uint8
}

type decodedHash struct {
	Raw       []byte
	Salt      []byte
	Time      uint32
	Memory    uint32
	Length    uint32
	Threads   uint8
	Version   int
	Algorithm string
}

type Hasher struct {
	cfg *Config
}

func New(cfg *Config) (*Hasher, error) {
	defaultConfig := &Config{
		Time:    defaultTime,
		Memory:  defaultMemory,
		Length:  defaultLength,
		Threads: defaultThreads,
	}

	if cfg == nil {
		cfg = defaultConfig
	}

	return &Hasher{
		cfg: cfg,
	}, nil
}

func (h *Hasher) Generate(password string) (*string, error) {
	salt, err := h.salt(defaultLength)
	if err != nil {
		return nil, fmt.Errorf("error occurred trying to generate salt: %v", err)
	}

	raw := argon2.IDKey(
		[]byte(password),
		salt,
		h.cfg.Time, h.cfg.Memory, h.cfg.Threads, h.cfg.Length,
	)

	encoded := fmt.Sprintf(
		pattern,
		argon2.Version,
		h.cfg.Memory,
		h.cfg.Time,
		h.cfg.Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(raw),
	)

	return &encoded, nil
}

func (h *Hasher) Verify(hash string, password string) (bool, error) {
	decoded, err := h.parse(hash)
	if err != nil {
		return false, fmt.Errorf("error occurred trying to verify hash: %v", err)
	}

	computed := argon2.IDKey(
		[]byte(password),
		decoded.Salt,
		decoded.Time,
		decoded.Memory,
		decoded.Threads,
		decoded.Length,
	)

	if subtle.ConstantTimeCompare(decoded.Raw, computed) == 0 {
		return false, fmt.Errorf("error occurred trying to verify hash: mismatch")
	}

	return true, nil
}

func (h *Hasher) parse(hash string) (*decodedHash, error) {
	components := strings.Split(hash, separator)

	for i, v := range components {
		log.Printf("index: %v - value: %v\n", i, v)
	}

	if len(components) != componentsLength {
		return nil, fmt.Errorf("invalid hash structure")
	}

	if !strings.HasPrefix(components[1], algorithm) {
		return nil, fmt.Errorf("unsupported algorithm variant")
	}

	var version int
	if _, err := fmt.Sscanf(components[2], "v=%d", &version); err != nil {
		return nil, err
	}

	var memory, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(components[3], "m=%d,t=%d,p=%d", &memory, &time, &threads); err != nil {
		return nil, err
	}

	salt, err := base64.RawStdEncoding.DecodeString(components[4])
	if err != nil {
		return nil, err
	}

	decoded, err := base64.RawStdEncoding.DecodeString(components[5])
	if err != nil {
		return nil, err
	}

	if len(decoded) > math.MaxUint32 {
		return nil, fmt.Errorf("decoded data too large: %d bytes exceeds max %d", len(decoded), math.MaxUint32)
	}
	length := uint32(len(decoded)) // #nosec G115 -- overflow check added above

	return &decodedHash{
		Algorithm: algorithm,
		Raw:       decoded,
		Salt:      salt,
		Time:      time,
		Memory:    memory,
		Length:    length,
		Threads:   threads,
		Version:   version,
	}, nil
}

func (h *Hasher) salt(size uint32) ([]byte, error) {
	salt := make([]byte, size)

	_, err := rand.Read(salt)
	if err != nil {
		return nil, err
	}

	return salt, nil
}
