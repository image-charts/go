package imagecharts

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"testing"
	"time"
)

func pie(options ...Option) ImageCharts {
	return New(options...).Cht("p").Chd("t:1,2,3").Chs("100x100")
}

// local starts a stand-in API and returns a chart pointing at it, so the HTTP
// behaviour is tested without the network.
func local(t *testing.T, handler http.HandlerFunc, options ...Option) ImageCharts {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	address, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, portText, err := net.SplitHostPort(address.Host)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	return pie(append([]Option{WithProtocol("http"), WithHost(host), WithPort(port)}, options...)...)
}

func TestToURL(t *testing.T) {
	const query = "?cht=p&chd=t%3A1%2C2%2C3&chs=100x100"

	for name, test := range map[string]struct {
		chart ImageCharts
		want  string
	}{
		"defaults":         {pie(), "https://image-charts.com/chart" + query},
		"zero value":       {ImageCharts{}.Cht("p").Chd("t:1,2,3").Chs("100x100"), "https://image-charts.com/chart" + query},
		"no parameter":     {New(), "https://image-charts.com/chart"},
		"custom domain":    {pie(WithProtocol("http"), WithHost("charts.example.com")), "http://charts.example.com/chart" + query},
		"custom port":      {pie(WithPort(8443)), "https://image-charts.com:8443/chart" + query},
		"custom pathname":  {pie(WithPathname("/internal/chart")), "https://image-charts.com/internal/chart" + query},
		"relative path":    {pie(WithPathname("internal")), "https://image-charts.com/internal" + query},
		"IPv6 host":        {pie(WithHost("::1"), WithPort(8080)), "https://[::1]:8080/chart" + query},
		"bracketed IPv6":   {pie(WithHost("[::1]")), "https://[::1]/chart" + query},
		"host with a port": {pie(WithHost("localhost:8080")), "https://localhost:8080/chart" + query},
	} {
		if got := test.chart.ToURL(); got != test.want {
			t.Errorf("%s: got %s, want %s", name, got, test.want)
		}
	}
}

// The signature below is the one the other Image-Charts SDKs assert for the same
// chart, account and secret.
func TestToURLSignsWhenAccountAndSecretAreSet(t *testing.T) {
	got := pie(WithSecret("plop")).Icac("test_fixture").ToURL()
	want := "https://image-charts.com/chart?cht=p&chd=t%3A1%2C2%2C3&chs=100x100&icac=test_fixture&ichm=71bd93758b49ed28fdabd23a0ff366fe7bf877296ea888b9aaf4ede7978bdc8d"
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestToURLDoesNotSignWithoutBothAccountAndSecret(t *testing.T) {
	for name, chart := range map[string]ImageCharts{
		"no secret":     pie().Icac("account"),
		"empty secret":  pie(WithSecret("")).Icac("account"),
		"no account":    pie(WithSecret("secret")),
		"empty account": pie(WithSecret("secret")).Icac(""),
	} {
		if got := chart.ToURL(); strings.Contains(got, "ichm=") {
			t.Errorf("%s: unexpected signature in %s", name, got)
		}
	}
}

func TestToURLReplacesAHandWrittenSignature(t *testing.T) {
	chart := pie(WithSecret("plop")).Icac("test_fixture")
	if got, want := chart.Ichm("stale").ToURL(), chart.ToURL(); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	if got := pie().Ichm("precomputed").ToURL(); !strings.HasSuffix(got, "&ichm=precomputed") {
		t.Errorf("without a secret the given signature must be kept, got %s", got)
	}
}

// fmt prints unexported fields, including those of a chart held by another
// value, where no method of the chart is called.
func TestPrintingAChartNeverShowsTheSecret(t *testing.T) {
	const secret = "do-not-log-me"
	chart := pie(WithSecret(secret)).Icac("account")
	exported := struct{ Chart ImageCharts }{chart}
	unexported := struct{ chart *ImageCharts }{&chart}

	for _, format := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		for _, value := range []any{chart, &chart, exported, unexported, []ImageCharts{chart}} {
			got := fmt.Sprintf(format, value)
			// %x and %d would show the secret encoded.
			for _, leak := range []string{secret, fmt.Sprintf("%x", secret), "100 111 45 110 111 116"} {
				if strings.Contains(got, leak) {
					t.Errorf("%s of %T shows the secret: %s", format, value, got)
				}
			}
		}
	}
}

func TestChartsAreImmutable(t *testing.T) {
	// Several parameters leave spare capacity in a slice grown by append, which
	// is when two derived charts would overwrite each other.
	base := New().Cht("p").Chd("t:1").Chs("10x10")
	before := base.ToURL()

	first := base.Chl("first")
	second := base.Chl("second")
	resized := base.Chs("20x20")

	if got := base.ToURL(); got != before {
		t.Errorf("base changed: %s", got)
	}
	if got := first.ToURL(); got != before+"&chl=first" {
		t.Errorf("first: %s", got)
	}
	if got := second.ToURL(); got != before+"&chl=second" {
		t.Errorf("second: %s", got)
	}
	if got := resized.ToURL(); !strings.HasSuffix(got, "cht=p&chd=t%3A1&chs=20x20") {
		t.Errorf("a parameter set twice must keep its position: %s", got)
	}
}

// Whatever the values, the server reads them back unchanged, and the signature
// matches the query string it precedes, which is what the API verifies.
func FuzzSignedURL(f *testing.F) {
	f.Add("Hello|World", "secret")
	f.Add("a&b=c#d?e%f+g h*i~j", "s3cr3t")
	f.Add("95K€ 📈\n\x00", "é")
	f.Add("&ichm=forged", "k")

	f.Fuzz(func(t *testing.T, label, secret string) {
		raw := New(WithSecret(secret)).Chl(label).Icac("account").ToURL()

		parsed, err := url.Parse(raw)
		if err != nil {
			t.Fatalf("invalid URL %q: %v", raw, err)
		}
		if got := parsed.Query().Get("chl"); got != label {
			t.Fatalf("chl: got %q, want %q", got, label)
		}
		if secret == "" {
			return
		}
		signedPart, signature, found := strings.Cut(parsed.RawQuery, "&ichm=")
		if !found {
			t.Fatalf("missing signature in %q", raw)
		}
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(signedPart))
		if want := hex.EncodeToString(mac.Sum(nil)); signature != want {
			t.Fatalf("signature: got %s, want %s", signature, want)
		}
	})
}

func TestRequestSendsTheQueryAndTheUserAgent(t *testing.T) {
	for name, test := range map[string]struct {
		options []Option
		account string
		want    string
	}{
		"default":              {want: "go-image-charts/latest"},
		"default with account": {account: "acme", want: "go-image-charts/latest (acme)"},
		"custom":               {options: []Option{WithUserAgent("ci-agent/1.0")}, account: "acme", want: "ci-agent/1.0"},
	} {
		var userAgent, requested string
		chart := local(t, func(_ http.ResponseWriter, r *http.Request) {
			userAgent, requested = r.UserAgent(), r.URL.RequestURI()
		}, test.options...)
		if test.account != "" {
			chart = chart.Icac(test.account)
		}

		if _, err := chart.ToBytes(context.Background()); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if userAgent != test.want {
			t.Errorf("%s: User-Agent %q, want %q", name, userAgent, test.want)
		}
		if !strings.HasSuffix(chart.ToURL(), requested) {
			t.Errorf("%s: requested %s, URL is %s", name, requested, chart.ToURL())
		}
	}
}

func TestAPIErrors(t *testing.T) {
	for name, test := range map[string]struct {
		validation, code string
		wantMessage      string
	}{
		"validation messages": {`[{"message":"\"chs\" is required"},{"message":"second"}]`, "IC_X", "\"chs\" is required\nsecond"},
		"code only":           {"", "IC_ACCOUNT_ID_NOT_FOUND", "IC_ACCOUNT_ID_NOT_FOUND"},
		"unreadable details":  {"not json", "IC_X", "IC_X"},
		"empty details":       {"[]", "IC_X", "IC_X"},
		"nothing":             {"", "", "Bad Request"},
	} {
		chart := local(t, func(w http.ResponseWriter, _ *http.Request) {
			if test.validation != "" {
				w.Header().Set("x-ic-error-validation", test.validation)
			}
			if test.code != "" {
				w.Header().Set("x-ic-error-code", test.code)
			}
			w.WriteHeader(http.StatusBadRequest)
		})

		image, err := chart.ToBytes(context.Background())

		var apiError *Error
		if !errors.As(err, &apiError) {
			t.Fatalf("%s: got %v, want an *Error", name, err)
		}
		want := Error{StatusCode: http.StatusBadRequest, Code: test.code, Message: test.wantMessage}
		if *apiError != want || image != nil {
			t.Errorf("%s: got %+v with %d bytes, want %+v", name, *apiError, len(image), want)
		}
		if got := err.Error(); got != "image-charts: "+test.wantMessage+" (HTTP 400)" {
			t.Errorf("%s: message %q", name, got)
		}
	}
}

func TestRequestsStopAtTheTimeoutOrWithTheContext(t *testing.T) {
	release := make(chan struct{})
	slow := func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	}

	short := local(t, slow, WithTimeout(20*time.Millisecond))
	unlimited := local(t, slow, WithTimeout(-1))
	t.Cleanup(func() { close(release) }) // runs before the servers close

	if _, err := short.ToBytes(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("timeout: got %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := unlimited.ToBytes(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("context: got %v", err)
	}
}

func TestToDataURI(t *testing.T) {
	for name, test := range map[string]struct {
		contentType string
		animated    bool
		want        string
	}{
		"type sent by the API":    {contentType: "image/svg+xml; charset=utf-8", want: "data:image/svg+xml;base64,aW1n"},
		"unusable type":           {contentType: "application/octet-stream", want: "data:image/png;base64,aW1n"},
		"unusable type, animated": {contentType: "text/plain", animated: true, want: "data:image/gif;base64,aW1n"},
	} {
		chart := local(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", test.contentType)
			_, _ = w.Write([]byte("img"))
		})
		if test.animated {
			chart = chart.Chan("100")
		}

		got, err := chart.ToDataURI(context.Background())
		if err != nil || got != test.want {
			t.Errorf("%s: got %q, %v, want %q", name, got, err, test.want)
		}
	}
}

func TestToFile(t *testing.T) {
	ok := local(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("img")) })
	refused := local(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) })
	directory := t.TempDir()

	path := filepath.Join(directory, "chart.png")
	if err := ok.ToFile(context.Background(), path); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(path); err != nil || string(content) != "img" {
		t.Errorf("got %q, %v", content, err)
	}

	if err := ok.ToFile(context.Background(), filepath.Join(directory, "missing", "chart.png")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("bad path: got %v", err)
	}

	untouched := filepath.Join(directory, "refused.png")
	var apiError *Error
	if err := refused.ToFile(context.Background(), untouched); !errors.As(err, &apiError) {
		t.Errorf("refused: got %v", err)
	}
	if _, err := os.Stat(untouched); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a failed download must not create the file: %v", err)
	}
}

func TestModuleVersion(t *testing.T) {
	dependency := func(version string, replace *debug.Module) *debug.BuildInfo {
		return &debug.BuildInfo{
			Main: debug.Module{Path: "example.com/app", Version: "v9.9.9"},
			Deps: []*debug.Module{{Path: modulePath, Version: version, Replace: replace}},
		}
	}

	for name, test := range map[string]struct {
		info *debug.BuildInfo
		want string
	}{
		"no build information": {nil, "latest"},
		"absent":               {&debug.BuildInfo{Main: debug.Module{Path: "example.com/app", Version: "v9.9.9"}}, "latest"},
		"dependency":           {dependency("v6.1.7", nil), "6.1.7"},
		"replaced by a folder": {dependency("v6.1.7", &debug.Module{Path: "../go"}), "latest"},
		"built in place":       {&debug.BuildInfo{Main: debug.Module{Path: modulePath, Version: "(devel)"}}, "latest"},
	} {
		if got := moduleVersion(test.info); got != test.want {
			t.Errorf("%s: got %q, want %q", name, got, test.want)
		}
	}
}
