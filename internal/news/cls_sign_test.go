package news

import "testing"

func TestCLSSignKnownVector(t *testing.T) {
	// 固定参数,与 openssl dgst 交叉验证的向量。
	const last = int64(1609459200)
	const rn = 20
	got := CLSSign(last, rn)
	want := "d53781a87dff87096e5dd8e79870d484" // md5(sha1_hex(qs))
	if got != want {
		t.Fatalf("sign=%q want %q", got, want)
	}
	qs := clsQueryString(last, rn)
	if qs != "app=CailianpressWeb&category=&last_time=1609459200&os=web&rn=20&sv=8.4.6" {
		t.Fatal(qs)
	}
}
