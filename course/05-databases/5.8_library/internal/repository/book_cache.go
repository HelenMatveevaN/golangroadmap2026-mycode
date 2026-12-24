package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"library/internal/domain"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

type BookRepository interface {
	Create(ctx context.Context, b *domain.Book) error
	GetByID(ctx context.Context, id int64) (*domain.Book, error)
	Update(ctx context.Context, b *domain.Book) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, search string, cursor int64, limit int) ([]domain.Book, error)
}

type CachedBookRepo struct {
	repo BookRepository
	rdb  *redis.Client
	ttl  time.Duration
}

func NewCachedBookRepo(repo BookRepository, rdb *redis.Client, ttl time.Duration) *CachedBookRepo {
	return &CachedBookRepo{
		repo: repo,
		rdb:  rdb,
		ttl:  ttl,
	}
}

func (c *CachedBookRepo) bookCacheKey(id int64) string {
	return fmt.Sprintf("book:%d", id)
}

func (c *CachedBookRepo) GetByID(ctx context.Context, id int64) (*domain.Book, error) {
	key := c.bookCacheKey(id)
	//ищем в редис
	val, err := c.rdb.Get(ctx, key).Result()
	if err == nil {
		//found in cache
		var b domain.Book
		if unmarshalErr := json.Unmarshal([]byte(val), &b); unmarshalErr == nil {
			log.Printf("[CACHE HIT] book id=%d", id)
			return &b, nil
		} else {
			log.Printf("[CACHE ERROR] failed to unmarshal book id=%d: %v", id, unmarshalErr)
		}
	} else if !errors.Is(err, redis.Nil) {
		// Redis упал или отвалился по таймауту!
		log.Printf("[REDIS ERROR] failed to get book id=%d: %v", id, err)
	}

	//нет в редисе
	b, err := c.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	//save in redis
	data, marshalErr := json.Marshal(b)
	if marshalErr != nil {
		log.Printf("[CACHE ERROR] failed to marshal book id=%d: %v", id, marshalErr)
		return b, nil
	}
	if setErr := c.rdb.Set(ctx, key, data, c.ttl).Err(); setErr != nil {
		log.Printf("[REDIS ERROR] failed to set book id=%d: %v", id, setErr)
	}

	return b, nil
}

func (c *CachedBookRepo) Update(ctx context.Context, b *domain.Book) error {
	//refresh in db
	if err := c.repo.Update(ctx, b); err != nil {
		return err
	}
	//invalidate cache after update
	key := c.bookCacheKey(b.ID)
	if err := c.rdb.Del(ctx, key).Err(); err != nil {
		log.Printf("[REDIS ERROR] failed to invalidate cache for book id=%d: %v", b.ID, err)
	} else {
		log.Printf("[CACHE INVALIDATE] book id=%d", b.ID)
	}

	return nil
}

func (c *CachedBookRepo) Delete(ctx context.Context, id int64) error {
	//refresh in db
	if err := c.repo.Delete(ctx, id); err != nil {
		return err
	}
	//invalidate cache after update
	key := c.bookCacheKey(id)
	if err := c.rdb.Del(ctx, key).Err(); err != nil {
		log.Printf("[REDIS ERROR] failed to invalidate cache for book id=%d: %v", id, err)
	} else {
		log.Printf("[CACHE INVALIDATE] book id=%d", id)
	}

	return nil
}

func (c *CachedBookRepo) Create(ctx context.Context, b *domain.Book) error {
	return c.repo.Create(ctx, b)
}

func (c *CachedBookRepo) List(ctx context.Context, search string, cursor int64, limit int) ([]domain.Book, error) {
	return c.repo.List(ctx, search, cursor, limit)
}
