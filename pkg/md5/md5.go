package md5

import (
	"crypto/md5"
	"encoding/hex"
)

// Sum 将参数转成md5
func Sum(data []byte) string {
	h := md5.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil))  // 转成32位16进制数
}