package main 

import (
	"fmt"
	"io"
	"log"
	"archive/tar"
	"os"
	"compress/gzip"
)

func main() {
	// read layer tar.gz
	path := os.Args[1]
	layer, err := os.Open(path)

	// create layer file reader
	if err != nil {
		log.Fatal(err)
	}
	gr, err := gzip.NewReader(layer)
	if err != nil {
		log.Fatal(err)
	}
	tr := tar.NewReader(gr)

	// print file name in layer
	count := 0
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(hdr.Name)
		count++
	}
	fmt.Fprintln("file num: %v", count)
}
