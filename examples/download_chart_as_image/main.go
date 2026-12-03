package main

import (
	"context"
	"log"

	imagecharts "github.com/image-charts/go/v6"
)

func main() {
	chart := imagecharts.New().Cht("p").Chd("t:60,40").Chs("700x190")

	if err := chart.ToFile(context.Background(), "chart.png"); err != nil {
		log.Fatal(err)
	}
}
