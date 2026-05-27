package auth

import (
	"context"
	"errors"
	"sync"

	"github.com/go-redis/redis/v8"

	"github.com/bitleak/lmstfy/config"
)

var (
	dummyCtx = context.TODO()
)

const TokenPrefix = "tk"

var ErrPoolNotExist error = errors.New("the pool was not exists")

// ErrTokenExist means the user-defined has already existed
var ErrTokenExist error = errors.New("the token has already existed")

type TokenManager struct {
	cli   *redis.Client
	cache map[string]bool // Caching {pool+namespace+token} => bool
	rwmu  sync.RWMutex
}

func tokenKey(pool, namespace string) string { _ = "STUB: not implemented"; return "" }

func cacheKey(pool, namespace, token string) string { _ = "STUB: not implemented"; return "" }

func NewTokenManager(cli *redis.Client) *TokenManager { _ = "STUB: not implemented"; return nil }

func (tm *TokenManager) isDefaultPool(pool string) bool { _ = "STUB: not implemented"; return false }

// New would create the token in pool
func (tm *TokenManager) New(pool, namespace, token, description string) (string, error) {
	_ = "STUB: not implemented"
	return "", nil
}

func (tm *TokenManager) Exist(pool, namespace, token string) (exist bool, err error) {
	_ = "STUB: not implemented"
	return false, nil
}

func (tm *TokenManager) Delete(pool, namespace, token string) error {
	_ = "STUB: not implemented"
	return nil
}

func (tm *TokenManager) List(pool, namespace string) (tokens map[string]string, err error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// Default pool

var _tokenManager *TokenManager

// Setup config auth redis client and token manager
func Setup(conf *config.Config) error { _ = "STUB: not implemented"; return nil }

func GetTokenManager() *TokenManager { _ = "STUB: not implemented"; return nil }
