package main

import (
	"context"
	"fmt"
	"log"

	imagecharts "github.com/image-charts/go/v6"
)

func main() {
	chart := imagecharts.New().Cht("p").Chd("t:60,40").Chs("700x190")

	png, err := chart.ToBytes(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(len(png), "bytes")
}
