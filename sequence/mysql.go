package sequence

import (
	"database/sql"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

const sqlReplaceIntoStub =`REPLACE INTO sequence (stub) VALUES ('a')`

type MySQL struct {
	conn sqlx.SqlConn
}

func NewMySQL(dsn string) Sequence {
	return &MySQL{
		conn: sqlx.NewMysql(dsn),
	}
}

// Next 取下一个号
func (m *MySQL) Next() (seq uint64,err error) {
	// 预编译sql
	var stmt sqlx.StmtSession
	stmt,err = m.conn.Prepare(sqlReplaceIntoStub)
	if err != nil {
		logx.Errorw("conn.Prepare failed",logx.Field("err",err.Error()))
		return 0,err
	}
	defer stmt.Close()

	// 执行
	var res sql.Result
	res, err = stmt.Exec()
	if err != nil {
		logx.Errorw("stmt.Exec failed",logx.Field("err",err.Error()))
		return 0,err
	}


	// 获取插入的id
	var lid int64
	lid, err = res.LastInsertId()
	if err != nil {
		logx.Errorw("res.LastInsertId failed",logx.Field("err",err.Error()))
		return 0,err
	}
	return uint64(lid),nil
}