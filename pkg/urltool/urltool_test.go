package urltool_test

import(
	"shortener/pkg/urltool"
	"testing"
)

func TestGetBasePath(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		targetUrl string
		want      string
		wantErr   bool
	}{
		{name: "基本示例",targetUrl: "https://liwenzhou.com/posts/go/golang-menu/",want: "golang-menu",wantErr: false},
		{name: "相对路径url",targetUrl: "xxxx/1234",want: "",wantErr: true},
		{name: "空字符串",targetUrl: "",want: "",wantErr: true},
		{name: "带query参数的url",targetUrl: "https://liwenzhou.com/posts/go/golang-menu/?a=1&b=2",want: "golang-menu",wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, gotErr := urltool.GetBasePath(tt.targetUrl)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("GetBasePath() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("GetBasePath() succeeded unexpectedly")
			}
			if got != tt.want {
				t.Errorf("GetBasePath() = %v, want %v", got, tt.want)
			}
		})
	}
}
