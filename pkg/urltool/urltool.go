package urltool

import (
	"errors"
	"net/url"
	"path"
)

// GetBasePath 获取url的最后一节 promise.cn/v1/show?name=xxx 返回show
func GetBasePath(targetUrl string) (string, error) {
	myUrl, err := url.Parse(targetUrl)
	if err != nil {
		return "", err
	}
	if len(myUrl.Host) == 0 {
		return "",errors.New("no host in targetUrl")
	}
	return path.Base(myUrl.Path), nil
}