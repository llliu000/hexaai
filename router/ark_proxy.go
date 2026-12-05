package router

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/volcengine/volc-sdk-golang/base"
)

var arkActionQuery = regexp.MustCompile(`(?i)(^|&)(Action|Version)=`)

// WithArkProxy forwards Ark API requests and passes other requests to next.
func WithArkProxy(next http.Handler) http.Handler {
	return withArkProxy(next, nil)
}

func withArkProxy(next http.Handler, transport http.RoundTripper) http.Handler {
	newProxy := func(host string) *httputil.ReverseProxy {
		upstream := &url.URL{Scheme: "https", Host: host}
		return &httputil.ReverseProxy{
			Transport: transport,
			Rewrite: func(p *httputil.ProxyRequest) {
				p.SetURL(upstream)
				// Keep the original query encoding for upstream signature verification.
				p.Out.URL.RawQuery = p.In.URL.RawQuery
			},
		}
	}
	dataProxy := newProxy("ark.cn-beijing.volces.com")
	actionProxy := newProxy("ark.cn-beijing.volcengineapi.com")

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch path := r.URL.Path; {
		case path == "/v1/models", strings.HasPrefix(path, "/api/v3/"):
			dataProxy.ServeHTTP(w, r)
		case path == "/" && arkActionQuery.MatchString(r.URL.RawQuery):
			r.Header.Del("X-Forwarded-Proto")
			r.Header.Del("X-Forwarded-For")
			r.Header.Del("X-Real-IP")

			credentials := base.Credentials{
				SecretAccessKey: os.Getenv("SecretAccessKey"),
				AccessKeyID:     os.Getenv("AccessKeyID"),
				Region:          "cn-beijing",
				Service:         "ark",
			}
			auth := r.Header.Get("Authorization")

			request := base.Sign4(r, credentials)
			sign4 := request.Header.Get("Authorization")

			if sign4 != auth {
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`
						{
						  "ResponseMetadata" : {
							"RequestId" : "20261205225845E7F0B9DD4345FD2222BA",
							"Action" : "CreateAssetGroup",
							"Version" : "2024-01-01",
							"Service" : "ark",
							"Region" : "cn-beijing",
							"Error" : {
							  "CodeN" : 100010,
							  "Code" : "SignatureDoesNotMatch",
							  "Message" : "The request signature we calculated does not match the signature you provided. Check your Secret Access Key and signing method. Consult the service documentation for details."
							}
						  }
						}
				`))
				return
			}
			request.Host = "ark.cn-beijing.volcengineapi.com"
			realRequest := base.Sign4(request, credentials)
			actionProxy.ServeHTTP(w, realRequest)
		default:
			next.ServeHTTP(w, r)
		}
	})
}
