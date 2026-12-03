package imagecharts_test

import (
	"fmt"

	imagecharts "github.com/image-charts/go/v6"
)

func ExampleImageCharts_ToURL() {
	chart := imagecharts.New().Cht("p").Chd("t:60,40").Chs("700x190")

	fmt.Println(chart.ToURL())
	// Output: https://image-charts.com/chart?cht=p&chd=t%3A60%2C40&chs=700x190
}

// A paid plan signs the URL with its SECRET_KEY.
func ExampleWithSecret() {
	chart := imagecharts.New(imagecharts.WithSecret("SECRET_KEY")).
		Icac("ACCOUNT_ID").
		Cht("p").
		Chd("t:60,40").
		Chs("700x190")

	fmt.Println(chart.ToURL())
	// Output: https://image-charts.com/chart?icac=ACCOUNT_ID&cht=p&chd=t%3A60%2C40&chs=700x190&ichm=ba858c67ff26bf99f1c761a6cd4e508f66f7b1a43af2f15b65a4f463d58d62fc
}
