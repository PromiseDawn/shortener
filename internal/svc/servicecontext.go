// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"shortener/internal/config"
	"shortener/model"
	"shortener/sequence"

	"github.com/zeromicro/go-zero/core/bloom"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config

	ShortUrlModel model.ShortUrlMapModel

	Sequence sequence.Sequence

	ShortUrlBlackList map[string]struct{}

	// bloom filter
	Filter *bloom.Filter
}

func NewServiceContext(c config.Config) *ServiceContext {
	conn := sqlx.NewMysql(c.ShortUrlDB.DSN)
	// 将配置文件中的黑名单转成map
	m := make(map[string]struct{}, len(c.ShortUrlBlackList))
	for _, v := range c.ShortUrlBlackList {
		m[v] = struct{}{}
	}
	// 初始化布隆过滤器
	store := redis.New(c.CacheRedis[0].Host,func(r *redis.Redis) {
		r.Type = redis.NodeType
	})
	filter := bloom.New(store,"bloom_filter",20*(1<<20))
	// 加载所有已有的短链接
	return &ServiceContext{
		Config: c,
		ShortUrlModel: model.NewShortUrlMapModel(conn,c.CacheRedis),
		Sequence: sequence.NewMySQL(c.Sequence.DSN),
		ShortUrlBlackList: m,
		Filter: filter,
	}
}

// todo: loadShortUrl 加载所有已有的短链接
func loadShortUrlToBloomFilter() {

}
