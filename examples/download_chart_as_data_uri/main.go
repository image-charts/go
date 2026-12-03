package main

import (
	"context"
	"fmt"
	"log"

	imagecharts "github.com/image-charts/go/v6"
)

func main() {
	chart := imagecharts.New().Cht("p").Chd("t:60,40").Chs("700x190")

	dataURI, err := chart.ToDataURI(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("<img src=%q>\n", dataURI)
}
