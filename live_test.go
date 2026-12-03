package imagecharts_test

import (
	"bytes"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	imagecharts "github.com/image-charts/go/v6"
)

// These tests call the real API. In CI, IMAGE_CHARTS_USER_AGENT identifies the
// runs so that they are not rate limited.
func liveChart(t *testing.T, options ...imagecharts.Option) imagecharts.ImageCharts {
	t.Helper()
	if userAgent := os.Getenv("IMAGE_CHARTS_USER_AGENT"); userAgent != "" {
		options = append(options, imagecharts.WithUserAgent(userAgent))
	} else {
		time.Sleep(3 * time.Second) // stay under the rate limit
	}
	options = append(options, imagecharts.WithTimeout(30*time.Second))
	return imagecharts.New(options...).Cht("p").Chd("t:1,2,3")
}

func TestLiveRendersAPNG(t *testing.T) {
	image, err := liveChart(t).Chs("2x2").ToBytes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(image, []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("not a PNG: %d bytes", len(image))
	}
}

func TestLiveRendersAnAnimatedGIF(t *testing.T) {
	dataURI, err := liveChart(t).Chs("2x2").Chan("100").ToDataURI(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(dataURI, "data:image/gif;base64,R0lGODlh") {
		t.Errorf("not a GIF: %.60s", dataURI)
	}
}

func TestLiveRefusals(t *testing.T) {
	for name, test := range map[string]struct {
		chart func(t *testing.T) imagecharts.ImageCharts
		want  []string
	}{
		"missing size": {
			func(t *testing.T) imagecharts.ImageCharts { return liveChart(t) },
			[]string{`"chs" is required`},
		},
		"account without signature": {
			func(t *testing.T) imagecharts.ImageCharts {
				return liveChart(t).Chs("2x2").Icac("test_fixture")
			},
			[]string{"icac", "ACCOUNT_ID", "ichm", "IC_MISSING_ENT_PARAMETER"},
		},
		"unknown account": {
			func(t *testing.T) imagecharts.ImageCharts {
				return liveChart(t, imagecharts.WithSecret("plop")).Chs("10x10").Icac("MY_ACCOUNT_ID")
			},
			[]string{"ACCOUNT_ID", "not found"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := test.chart(t).ToBytes(context.Background())

			var apiError *imagecharts.Error
			if !errors.As(err, &apiError) {
				t.Fatalf("got %v, want an *Error", err)
			}
			for _, term := range test.want {
				if strings.Contains(apiError.Message, term) || apiError.Code == term {
					return
				}
			}
			t.Errorf("unexpected refusal: %+v", *apiError)
		})
	}
}
