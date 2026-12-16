package main

import ("fmt")

const MAX_DATA = 1000

type Wisudawan struct {
	nim      string
	nama     string
	eprt     int
	semester int
	ipk      float64
}

func main() {
	var data [MAX_DATA]Wisudawan
	n := 0

	for n < MAX_DATA {
		var nim string
		if _, err := fmt.Scan(&nim); err != nil {
			break
		}
		if nim == "none" {
			break
		}

		var w Wisudawan
		w.nim = nim