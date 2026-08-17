package connect

import (
	"testing"

	"github.com/smartystreets/goconvey/convey"
)

func TestGet(t *testing.T) {
	convey.Convey("基础用例",t,func ()  {
		url := "https://liwenzhou.com/posts/go/unit-test-5/"
		got := Get(url)
		convey.ShouldBeTrue(got)
	})
	convey.Convey("不通过示例",t,func ()  {
		url := "/posts/go/unit-test-5/"
		got := Get(url)
		convey.ShouldBeFalse(got)
	})
}