// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"database/sql"
	"errors"

	"shortener/internal/svc"
	"shortener/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

var (
	Err404 = errors.New("404")
)

type ShowLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewShowLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ShowLogic {
	return &ShowLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ShowLogic) Show(req *types.ShowReq) (resp *types.ShowResp, err error) {
	// 1. 根据短链接查询对应长链接
	// 1.0 布隆过滤器
	// a. 基于内存版本，服务重启后就没了，所以每次重启都要重新加载一下已有的短链接

	// b. 基于Redis版本
	exist,err := l.svcCtx.Filter.Exists([]byte(req.ShortUrl))
	if err != nil {
		logx.Errorw("bloom filter failed",logx.Field("err",err.Error()))
	}

	if !exist {
		return nil, Err404
	}
	// 1.1 singleflight 解决缓存穿透
	// go-zero的缓存支持singleflight
	u, err := l.svcCtx.ShortUrlModel.FindOneBySurl(
		l.ctx,
		sql.NullString{String: req.ShortUrl,Valid: true},
	)
	if err != nil {
		if err == sqlx.ErrNotFound{
			return nil, Err404
		}
		logx.Errorw("ShortUrlModel.FindOneBySurl failed",logx.Field("err",err.Error()))
		return nil, err
	}
	// 2. 返回响应
	return &types.ShowResp{LongUrl: u.Lurl.String},nil
}
