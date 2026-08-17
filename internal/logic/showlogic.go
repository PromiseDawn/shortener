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
	u, err := l.svcCtx.ShortUrlModel.FindOneBySurl(
		l.ctx,
		sql.NullString{String: req.ShortUrl,Valid: true},
	)
	if err != nil {
		if err == sqlx.ErrNotFound{
			return nil,errors.New("404")
		}
		logx.Errorw("ShortUrlModel.FindOneBySurl failed",logx.Field("err",err.Error()))
		return nil, err
	}
	// 2. 返回响应
	return &types.ShowResp{LongUrl: u.Lurl.String},nil
}
