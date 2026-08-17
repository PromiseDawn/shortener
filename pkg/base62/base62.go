package base62

import (
	"math"
	"strings"
)

// 62进制的转换

// 0-9 --> 0-9
// a-z --> 10-35
// A-Z --> 36-61

const (
	// base62Str = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	// base62Str = "glmnoB01234PHIJKVWXyzeCDEFRShAG89a567xTUuvwfObpqrstLMNQcdijkYZ"
	base = 62
)

var (
	base62Str string
)

func MustInit(bs string) {
	if len(bs) == 0 {
		panic("need base string")
	}
	base62Str = bs
}

// Int2String 十进制数转62进制字符串
func Int2String(seq uint64) string {
	if seq == 0 {
		return string(base62Str[0])
	}

	bl := []byte{}
	for seq > 0 {
		mod := seq % base
		div := seq / base
		bl = append(bl, base62Str[mod])
		seq = div
	}

	return string(reverse(bl))
} 

func String2Int(s string) (seq uint64) {
	bl := []byte(s)
	bl = reverse(bl)
	for idx, b := range bl {
		ibase := math.Pow(62, float64(idx))
		seq += uint64(strings.Index(base62Str,string(b))) * uint64(ibase)
	}
	return seq
}

func reverse(s []byte) []byte {
	for i,j := 0, len(s)-1; i < len(s)/2; i,j = i+1,j-1 {
		s[i],s[j] = s[j],s[i]
	}
	return s
}