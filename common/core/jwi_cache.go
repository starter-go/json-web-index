package core

import "github.com/starter-go/json-web-index/common/api/jwi"

type singleCacheKey string

type singleCacheHolder struct {
	key   singleCacheKey
	cache *jwi.Cache
}
