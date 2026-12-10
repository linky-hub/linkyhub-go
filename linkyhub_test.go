package linkyhub

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func server(t *testing.T, statuses ...int) (*httptest.Server, *[]*http.Request, *[]string) {
	var reqs []*http.Request
	var bodies []string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		reqs, bodies = append(reqs, r), append(bodies, string(b))
		st := statuses[len(reqs)-1]
		w.Header().Set("Content-Type", "application/json")
		if st == 429 {
			w.Header().Set("Retry-After", "0")
		}
		w.WriteHeader(st)
		io.WriteString(w, `{"data":[],"nextCursor":null,"error":"x","message":"x"}`)
	}))
	t.Cleanup(s.Close)
	return s, &reqs, &bodies
}

func TestListProducts(t *testing.T) {
	s, reqs, _ := server(t, 200)
	lh, err := New("ak_test", WithBaseURL(s.URL+"/api/v3/"))
	if err != nil {
		t.Fatal(err)
	}
	page, _, err := lh.ProductsAPI.ProductsList(context.Background()).Limit(5).Execute()
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Data) != 0 {
		t.Fatal("want empty page")
	}
	r := (*reqs)[0]
	if r.URL.String() != "/api/v3/products?limit=5" || r.Header.Get("Authorization") != "Bearer ak_test" || r.Header.Get("User-Agent") != "linkyhub-go/"+Version {
		t.Fatalf("bad request %s %v", r.URL, r.Header)
	}
}

func TestRetriesAndResendsBody(t *testing.T) {
	s, reqs, bodies := server(t, 429, 503, 200)
	lh, _ := New("ak", WithBaseURL(s.URL))
	lh.GetConfig().HTTPClient.Transport.(*retryTransport).sleep = func(time.Duration) {}
	req, _ := http.NewRequest("POST", s.URL+"/x", io.NopCloser(stringsReader("hello")))
	resp, err := lh.GetConfig().HTTPClient.Do(req)
	if err != nil || resp.StatusCode != 200 || len(*reqs) != 3 {
		t.Fatalf("err=%v reqs=%d", err, len(*reqs))
	}
	for _, b := range *bodies {
		if b != "hello" {
			t.Fatalf("body not resent: %q", b)
		}
	}
}

func TestGivesUp(t *testing.T) {
	s, reqs, _ := server(t, 500, 500)
	lh, _ := New("ak", WithBaseURL(s.URL), WithMaxRetries(1))
	lh.GetConfig().HTTPClient.Transport.(*retryTransport).sleep = func(time.Duration) {}
	_, resp, err := lh.ProductsAPI.ProductsList(context.Background()).Execute()
	if err == nil || resp.StatusCode != 500 || len(*reqs) != 2 {
		t.Fatalf("err=%v reqs=%d", err, len(*reqs))
	}
}

func TestBackoff(t *testing.T) {
	if backoff(0, "2") != 2*time.Second || backoff(1, "") != time.Second {
		t.Fatal("backoff")
	}
}

func TestEmptyKey(t *testing.T) {
	if _, err := New(""); err == nil {
		t.Fatal("want error")
	}
}

type sr struct{ s string }

func (r *sr) Read(p []byte) (int, error) {
	if r.s == "" {
		return 0, io.EOF
	}
	n := copy(p, r.s)
	r.s = r.s[n:]
	return n, nil
}
func stringsReader(s string) io.Reader { return &sr{s} }
