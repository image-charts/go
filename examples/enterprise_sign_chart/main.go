package main

import (
	"fmt"

	imagecharts "github.com/image-charts/go/v6"
)

func main() {
	url := imagecharts.New(imagecharts.WithSecret("SECRET_KEY")).
		Icac("ACCOUNT_ID").
		Cht("p3").          // pie chart
		Chs("700x190").     // 700px x 190px
		Chd("t:60,40").     // two data points
		Chl("Hello|World"). // one label per slice
		ToURL()             // the signed URL

	fmt.Println(url)
}
