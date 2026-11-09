// Main creates a dummy record and writes it to "./rec" file.
// Useful to inspect the output using `hexdump -C rec`.
package main

import (
	"fmt"
	"log"
	"os"
	"victor23k/kego"
)

func main() {
	key := "key1"
	val := "val1"

	rec := kego.NewRecord([]byte(key), []byte(val))

	binaryRec, err := rec.MarshalBinary()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stdout, "length: %v\n", len(binaryRec))
	fmt.Fprintf(os.Stdout, "contents: %X\n", binaryRec)
	err = os.WriteFile("rec", binaryRec, 0666)
	if err != nil {
		log.Fatal(err)
	}
}
