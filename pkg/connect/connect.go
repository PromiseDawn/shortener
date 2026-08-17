package connect

import (
	"net/http"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
)

var client = &http.Client{
	Transport: &http.Transport{
		DisableKeepAlives: true,
	},
	Timeout: 2 * time.Second,
}

// Get 发起http get请求，判断链接是否能ping通
func Get(url string) bool {
	resq,err := client.Get(url)
	if err != nil {
		logx.Errorw("http request Get failed",logx.Field("err",err.Error()))
		return false
	}
	resq.Body.Close()
	return resq.StatusCode== http.StatusOK // 不接受跳转链接
}