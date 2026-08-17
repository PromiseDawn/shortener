// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package logic

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"shortener/internal/svc"
	"shortener/internal/types"
	"shortener/model"
	"shortener/pkg/base62"
	"shortener/pkg/connect"
	"shortener/pkg/md5"
	"shortener/pkg/urltool"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ConvertLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConvertLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConvertLogic {
	return &ConvertLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConvertLogic) Convert(req *types.ConvertReq) (resp *types.ConvertResp, err error) {
	// 1. 校验输入的参数
	// 1.1 参数是否为空 (使用validator包在handler层做过校验了)
	// 1.2 需要转链的长链是否能够ping通
	if !connect.Get(req.LongUrl) {
		logx.Errorf("lurl param is not in use")
		return nil, err
	}
	// 1.3 长链是否已经转成短链（数据库中能否查到长链记录）
	// 1.3.1 将长链转成md5
	md5Value := md5.Sum([]byte(req.LongUrl))
	// 1.3.2 用md5去数据库查是否有记录
	u, err := l.svcCtx.ShortUrlModel.FindOneByMd5(l.ctx, sql.NullString{String: md5Value, Valid: true})
	if err != sqlx.ErrNotFound {
		if err == nil {
			// 数据库中有记录
			return nil, fmt.Errorf("该链接已被转链为%s", u.Surl.String)
		}
		logx.Errorw("ShortUrlModel.FindOneByMd5 failed", logx.Field("err", err.Error()))
		return nil, err
	}
	// 1.4 参数是否是短链（循环转链）
	// 输入的是一个完整的url promise.cn/1v6ll?name=zhangsan
	basePath, err := urltool.GetBasePath(req.LongUrl)
	if err != nil {
		logx.Errorw("url.Parse failed", logx.Field("lurl", req.LongUrl), logx.Field("err", err.Error()))
		return nil, err
	}
	_, err = l.svcCtx.ShortUrlModel.FindOneBySurl(l.ctx, sql.NullString{String: basePath, Valid: true})
	if err != sqlx.ErrNotFound {
		if err == nil {
			// 数据库中有记录
			return nil, errors.New("该链接已经是短链了")
		}
		logx.Errorw("ShortUrlModel.FindOneBySurl failed", logx.Field("err", err.Error()))
		return nil, err
	}

	var short string
	for {
		// 2. 取号 基于mysql实现的发号器 使用replace into语句
		var seq uint64
		seq, err = l.svcCtx.Sequence.Next()
		if err != nil {
			logx.Errorw("Sequence.Next failed", logx.Field("err", err.Error()))
			return nil, err
		}
		fmt.Println(seq)
		// 3. 根据下发的号生成短链
		// 3.1 安全性
		// 3.2 短链黑名单避免违规词或路由
		short = base62.Int2String(seq)
		if _, ok := l.svcCtx.ShortUrlBlackList[short]; !ok {
			break
		}
	}
	// 4. 记录长链和短链的映射关系
	if _, err = l.svcCtx.ShortUrlModel.Insert(
		l.ctx,
		&model.ShortUrlMap{
			Lurl: sql.NullString{String: req.LongUrl, Valid: true},
			Md5:  sql.NullString{String: md5Value, Valid: true},
			Surl: sql.NullString{String: short, Valid: true},
		},
	); err != nil {
		logx.Errorw("ShortUrlModel.Insert failed", logx.Field("err", err.Error()))
		return nil, err
	}
	// 将短链接加到布隆过滤器中
	if err = l.svcCtx.Filter.Add([]byte(short)); err != nil {
		logx.Errorw("Filter.Add failed", logx.Field("err", err.Error()))
	}

	// 5. 返回响应
	shortUrl := l.svcCtx.Config.ShortDomain + short
	return &types.ConvertResp{ShortUrl: shortUrl},nil
}
