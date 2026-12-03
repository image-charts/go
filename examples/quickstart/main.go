package main

import (
	"context"
	"log"

	imagecharts "github.com/image-charts/go/v6"
)

func main() {
	chart := imagecharts.New().
		Cht("p").           // pie chart
		Chd("t:60,40").     // two data points
		Chl("Hello|World"). // one label per slice
		Chs("700x190")      // 700px x 190px

	log.Println(chart.ToURL())

	if err := chart.ToFile(context.Background(), "chart.png"); err != nil {
		log.Fatal(err)
	}
}
