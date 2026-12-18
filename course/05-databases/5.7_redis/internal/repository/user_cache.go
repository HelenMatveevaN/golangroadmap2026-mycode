package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type UserRepository interface {
	Create(ctx context.Context, u *User) error
	GetByID(ctx context.Context, id int64) (*User, error)
	Update(ctx context.Context, u *User) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, limit, offset uint64) ([]User, error)
}

type CachedUserRepo struct {
	repo UserRepository
	rdb  *redis.Client
	ttl  time.Duration
}

func NewCachedUserRepo(repo UserRepository, rdb *redis.Client, ttl time.Duration) *CachedUserRepo {
	return &CachedUserRepo{
		repo: repo,
		rdb:  rdb,
		ttl:  ttl,
	}
}

func (c *CachedUserRepo) userCacheKey(id int64) string {
	return fmt.Sprintf("user:%d", id)
}

func (c *CachedUserRepo) Create(ctx context.Context, u *User) error {
	return c.repo.Create(ctx, u)
}

func (c *CachedUserRepo) GetByID(ctx context.Context, id int64) (*User, error) {
	key := c.userCacheKey(id)

	// Ищем пользователя в Redis
	val, err := c.rdb.Get(ctx, key).Result()
	if err == nil {
		// Нашли в кэше!
		var u User
		if unmarshalErr := json.Unmarshal([]byte(val), &u); unmarshalErr == nil {
			log.Printf("[CACHE HIT] user id=%d", id)
			return &u, nil
		} else {
			log.Printf("[CACHE ERROR] failed to unmarshal user id=%d: %v", id, unmarshalErr)
		}
	} else if !errors.Is(err, redis.Nil) {
		// Redis упал или отвалился по таймауту!
		log.Printf("[REDIS ERROR] failed to get user id=%d: %v", id, err)
	}

	// 4. Cache Miss или сбой Redis: запрашиваем из БД
	u, err := c.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 5. Сохраняем в Redis (ошибки записи только логируем)
	data, marshalErr := json.Marshal(u)
	if marshalErr != nil {
		log.Printf("[CACHE ERROR] failed to marshal user id=%d: %v", id, marshalErr)
		return u, nil
	}

	if setErr := c.rdb.Set(ctx, key, data, c.ttl).Err(); setErr != nil {
		log.Printf("[REDIS ERROR] failed to set user id=%d: %v", id, setErr)
	}

	return u, nil
}

func (c *CachedUserRepo) Update(ctx context.Context, u *User) error {
	// 1. Сначала обновляем в БД
	if err := c.repo.Update(ctx, u); err != nil {
		return err
	}

	// 2. Инвалидируем кэш после успешного обновления
	key := c.userCacheKey(u.ID)
	if err := c.rdb.Del(ctx, key).Err(); err != nil {
		log.Printf("[REDIS ERROR] failed to invalidate cache for user id=%d: %v", u.ID, err)
	} else {
		log.Printf("[CACHE INVALIDATE] user id=%d", u.ID)
	}

	return nil
}

func (c *CachedUserRepo) Delete(ctx context.Context, id int64) error {
	// 1. Сначала удаляем из БД
	if err := c.repo.Delete(ctx, id); err != nil {
		return err
	}

	// 2. Инвалидируем кэш после успешного удаления
	key := c.userCacheKey(id)
	if err := c.rdb.Del(ctx, key).Err(); err != nil {
		log.Printf("[REDIS ERROR] failed to invalidate cache for user id=%d: %v", id, err)
	} else {
		log.Printf("[CACHE INVALIDATE] user id=%d", id)
	}

	return nil
}

func (c *CachedUserRepo) List(ctx context.Context, limit, offset uint64) ([]User, error) {
	return c.repo.List(ctx, limit, offset)
}
