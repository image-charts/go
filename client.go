// Package imagecharts is the official Go client for the Image-Charts API
// (https://image-charts.com): it builds URLs of static chart images and
// downloads those images.
//
// Build a chart by chaining parameter methods, then ask for its URL or its
// image:
//
//	chart := imagecharts.New().Cht("p").Chd("t:60,40").Chs("100x100")
//	url := chart.ToURL()
//	png, err := chart.ToBytes(ctx)
//
// An ImageCharts value is immutable: each method returns a new value, so a base
// chart can be shared between goroutines and reused to derive other charts.
//
// Image-Charts is an independent service. It is not affiliated with, endorsed by
// or sponsored by Google. Google Image Charts and Google Fonts are trademarks of
// Google LLC, named in this documentation only to describe compatibility.
package imagecharts

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// ImageCharts describes one chart and how to reach the API. Create it with New.
type ImageCharts struct {
	settings
	query []parameter
}

// settings is how to reach the API: what the options configure.
type settings struct {
	protocol string
	host     string
	port     int
	pathname string
	timeout  time.Duration
	// secret is a pointer so that printing a chart, or any value holding one,
	// shows an address and never the SECRET_KEY.
	secret    *string
	userAgent string
}

type parameter struct {
	name  string
	value string
}

// Option configures the access to the API. An option given its zero value
// ("" or 0) keeps the default.
type Option func(*settings)

// WithSecret sets the SECRET_KEY of a paid plan. Together with the Icac
// parameter (your ACCOUNT_ID), it signs every URL with HMAC-SHA256.
func WithSecret(secret string) Option {
	return func(s *settings) { s.secret = &secret }
}

// WithProtocol sets the protocol, "https" by default. An Image-Charts custom
// domain has no TLS: use "http" with it.
func WithProtocol(protocol string) Option {
	return func(s *settings) { s.protocol = protocol }
}

// WithHost sets the API host, "image-charts.com" by default. Use it for a
// custom domain (paid plans) or for an On-Premise installation.
func WithHost(host string) Option {
	return func(s *settings) { s.host = host }
}

// WithPort sets the API port. By default it is the port of the protocol.
func WithPort(port int) Option {
	return func(s *settings) { s.port = port }
}

// WithPathname sets the API path, "/chart" by default (On-Premise only).
func WithPathname(pathname string) Option {
	return func(s *settings) { s.pathname = pathname }
}

// WithTimeout limits the duration of each request, 5 seconds by default. A
// negative duration removes the limit, leaving only the one of the context.
func WithTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.timeout = timeout }
}

// WithUserAgent replaces the User-Agent header sent with each request.
func WithUserAgent(userAgent string) Option {
	return func(s *settings) { s.userAgent = userAgent }
}

// New returns an empty chart. Without options it targets
// https://image-charts.com/chart on the free tier.
func New(options ...Option) ImageCharts {
	var c ImageCharts
	for _, option := range options {
		option(&c.settings)
	}
	return c
}

// with returns a copy of the chart with one parameter set. A parameter that is
// already set keeps its position. The query slice is never shared between two
// charts, so deriving a chart cannot alter another one.
func (c ImageCharts) with(name, value string) ImageCharts {
	query := make([]parameter, len(c.query), len(c.query)+1)
	copy(query, c.query)
	c.query = query

	for i := range query {
		if query[i].name == name {
			query[i].value = value
			return c
		}
	}
	c.query = append(query, parameter{name: name, value: value})
	return c
}

func (c ImageCharts) value(name string) string {
	for _, p := range c.query {
		if p.name == name {
			return p.value
		}
	}
	return ""
}

// ToURL returns the URL of the chart image. When both the Icac parameter and a
// secret are set, the URL is signed: the "ichm" parameter is the HMAC-SHA256 of
// the query string that precedes it.
func (c ImageCharts) ToURL() string {
	signed := c.secret != nil && *c.secret != "" && c.value("icac") != ""

	pairs := make([]string, 0, len(c.query))
	for _, p := range c.query {
		if signed && p.name == "ichm" {
			continue // replaced by the signature computed below
		}
		pairs = append(pairs, url.QueryEscape(p.name)+"="+url.QueryEscape(p.value))
	}
	query := strings.Join(pairs, "&")
	if signed {
		mac := hmac.New(sha256.New, []byte(*c.secret))
		mac.Write([]byte(query))
		query += "&ichm=" + hex.EncodeToString(mac.Sum(nil))
	}

	endpoint := url.URL{
		Scheme:   orDefault(c.protocol, defaultProtocol),
		Host:     c.authority(),
		Path:     "/" + strings.TrimPrefix(orDefault(c.pathname, defaultPathname), "/"),
		RawQuery: query,
	}
	return endpoint.String()
}

// authority is the "host[:port]" part of the URL.
func (c ImageCharts) authority() string {
	host := orDefault(c.host, defaultHost)
	// A bare IPv6 address needs brackets in a URL.
	if ip := net.ParseIP(host); ip != nil && strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	if c.port == 0 {
		return host
	}
	return host + ":" + strconv.Itoa(c.port)
}

func orDefault(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

// Error is the answer of the API when it refuses to render a chart. Retrieve it
// with errors.As.
type Error struct {
	// StatusCode is the HTTP status of the response.
	StatusCode int
	// Code is the Image-Charts error code, empty when the API sent none.
	Code string
	// Message explains the refusal.
	Message string
}

func (e *Error) Error() string {
	return fmt.Sprintf("image-charts: %s (HTTP %d)", e.Message, e.StatusCode)
}

func newError(response *http.Response) *Error {
	code := response.Header.Get("x-ic-error-code")

	var violations []struct {
		Message string `json:"message"`
	}
	var messages []string
	if json.Unmarshal([]byte(response.Header.Get("x-ic-error-validation")), &violations) == nil {
		for _, violation := range violations {
			messages = append(messages, violation.Message)
		}
	}

	message := strings.TrimSpace(strings.Join(messages, "\n"))
	message = orDefault(message, orDefault(code, http.StatusText(response.StatusCode)))

	return &Error{StatusCode: response.StatusCode, Code: code, Message: message}
}

// fetch downloads the chart image and returns it with its Content-Type.
func (c ImageCharts) fetch(ctx context.Context) ([]byte, string, error) {
	timeout := c.timeout
	if timeout == 0 {
		timeout = defaultTimeout
	}
	if timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.ToURL(), nil)
	if err != nil {
		return nil, "", fmt.Errorf("image-charts: %w", err)
	}
	request.Header.Set("User-Agent", c.userAgentHeader())

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return nil, "", fmt.Errorf("image-charts: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, "", newError(response)
	}

	image, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, "", fmt.Errorf("image-charts: reading the image: %w", err)
	}
	return image, response.Header.Get("Content-Type"), nil
}

// ToBytes downloads the chart image. The error is an *Error when the API refused
// the request.
func (c ImageCharts) ToBytes(ctx context.Context) ([]byte, error) {
	image, _, err := c.fetch(ctx)
	return image, err
}

// ToFile downloads the chart image and writes it to path. Nothing is written
// when the download fails.
func (c ImageCharts) ToFile(ctx context.Context, path string) error {
	image, err := c.ToBytes(ctx)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, image, 0o644); err != nil {
		return fmt.Errorf("image-charts: %w", err)
	}
	return nil
}

// ToDataURI downloads the chart image and returns it as a base64 data URI, ready
// for the src attribute of an <img> tag.
func (c ImageCharts) ToDataURI(ctx context.Context) (string, error) {
	image, contentType, err := c.fetch(ctx)
	if err != nil {
		return "", err
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.HasPrefix(mediaType, "image/") {
		mediaType = "image/png"
		if c.value("chan") != "" {
			mediaType = "image/gif"
		}
	}
	return "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(image), nil
}

func (c ImageCharts) userAgentHeader() string {
	if c.userAgent != "" {
		return c.userAgent
	}
	info, _ := debug.ReadBuildInfo()
	header := "go-image-charts/" + moduleVersion(info)
	if account := c.value("icac"); account != "" {
		header += " (" + account + ")"
	}
	return header
}

// moduleVersion is the version of this module in the running program, as
// recorded by the Go toolchain, or "latest" when it recorded none.
func moduleVersion(info *debug.BuildInfo) string {
	if info == nil {
		return "latest"
	}
	for _, module := range append([]*debug.Module{&info.Main}, info.Deps...) {
		if module.Path != modulePath {
			continue
		}
		if module.Replace != nil {
			module = module.Replace
		}
		if version, tagged := strings.CutPrefix(module.Version, "v"); tagged {
			return version
		}
	}
	return "latest"
}
