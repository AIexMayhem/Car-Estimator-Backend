package database

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nikita-itmo-gh-acc/car_estimator_authorization/domain"
	"github.com/redis/go-redis/v9"
)

var ErrSessionNotFound = errors.New("session not found")

type SessionRepository struct{ client *redis.Client }

func NewSessionRepository(conf *Config) (*SessionRepository, error) {
	options, err := redis.ParseURL(conf.GetRedisConnString())
	if err != nil {
		return nil, err
	}
	client := redis.NewClient(options)
	if err := client.Ping(context.Background()).Err(); err != nil {
		client.Close()
		return nil, err
	}
	return &SessionRepository{client}, nil
}

func sessionKey(token string) string { return fmt.Sprintf("session:%x", sha256.Sum256([]byte(token))) }
func index(id uuid.UUID) string      { return "sessions:" + id.String() }

// Replace only a live session. Concurrent refreshes cannot both consume it.
var replaceSession = redis.NewScript(`
if KEYS[1] ~= KEYS[2] then
 if redis.call("DEL", KEYS[1]) == 0 then return 0 end
 redis.call("SREM",KEYS[3],KEYS[1])
end
redis.call("SET",KEYS[2],ARGV[1],"PX",ARGV[2])
redis.call("SADD",KEYS[3],KEYS[2])
redis.call("PEXPIRE",KEYS[3],ARGV[2])
return 1`)

func (r *SessionRepository) Save(ctx context.Context, s *domain.Session, ttl time.Duration) (string, error) {
	return r.Rotate(ctx, "", s, ttl)
}
func (r *SessionRepository) Rotate(ctx context.Context, old string, s *domain.Session, ttl time.Duration) (string, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return "", err
	}
	var raw [32]byte
	if _, err = rand.Read(raw[:]); err != nil {
		return "", err
	}
	token := hex.EncodeToString(raw[:])
	if old == "" {
		old = token
	}
	n, err := replaceSession.Run(ctx, r.client, []string{sessionKey(old), sessionKey(token), index(s.UserId)}, data, ttl.Milliseconds()).Int()
	if err != nil {
		return "", err
	}
	if n != 1 {
		return "", ErrSessionNotFound
	}
	return token, nil
}
func (r *SessionRepository) Delete(ctx context.Context, token string) error {
	s, err := r.Get(ctx, token)
	if err != nil {
		return err
	}
	key := sessionKey(token)
	var deleted *redis.IntCmd
	_, err = r.client.TxPipelined(ctx, func(p redis.Pipeliner) error {
		deleted = p.Del(ctx, key)
		p.SRem(ctx, index(s.UserId), key)
		return nil
	})
	if err == nil && deleted.Val() == 0 {
		return ErrSessionNotFound
	}
	return err
}
func (r *SessionRepository) DeleteUserSessions(ctx context.Context, id uuid.UUID) error {
	return r.client.Eval(ctx, `for _,k in ipairs(redis.call("SMEMBERS",KEYS[1])) do redis.call("DEL",k) end return redis.call("DEL",KEYS[1])`, []string{index(id)}).Err()
}
func (r *SessionRepository) Get(ctx context.Context, token string) (*domain.Session, error) {
	return r.read(ctx, sessionKey(token))
}
func (r *SessionRepository) read(ctx context.Context, key string) (*domain.Session, error) {
	data, err := r.client.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrSessionNotFound
	}
	if err != nil {
		return nil, err
	}
	var s domain.Session
	if err = json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}
func (r *SessionRepository) GetUserSessions(ctx context.Context, id uuid.UUID) ([]*domain.Session, error) {
	keys, err := r.client.SMembers(ctx, index(id)).Result()
	if err != nil {
		return nil, err
	}
	var sessions []*domain.Session
	for _, key := range keys {
		s, err := r.read(ctx, key)
		if errors.Is(err, ErrSessionNotFound) {
			r.client.SRem(ctx, index(id), key)
			continue
		}
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}
func (r *SessionRepository) Exit() { _ = r.client.Close() }
