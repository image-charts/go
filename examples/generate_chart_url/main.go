package main

import (
	"fmt"

	imagecharts "github.com/image-charts/go/v6"
)

func main() {
	url := imagecharts.New().
		Cht("p").
		Chd("t:60,40").
		Chs("700x190").
		ToURL()

	fmt.Println(url)
	// https://image-charts.com/chart?cht=p&chd=t%3A60%2C40&chs=700x190
}
