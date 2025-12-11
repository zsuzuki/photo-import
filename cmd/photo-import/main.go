package main

import (
	"flag"
	"fmt"
	"log"

	"photo-import/internal/importer"
)

func main() {
	src := flag.String("src", "", "Source directory (SD card path)")
	dst := flag.String("dst", "", "Destination directory")
	dry := flag.Bool("dry-run", false, "Show actions without copying")
	parallel := flag.Int("parallel", 4, "Number of concurrent workers")
	event := flag.String("event", "", "Event name to append to the date folder (optional)")
	eject := flag.Bool("eject", false, "Eject the source volume after import")

	flag.Parse()

	if *src == "" || *dst == "" {
		log.Fatal("--src と --dst は必須です")
	}

	opt := importer.Options{
		Src:      *src,
		Dst:      *dst,
		DryRun:   *dry,
		Parallel: *parallel,
		Event:    *event,
		Eject:    *eject,
	}

	if err := importer.Run(opt); err != nil {
		log.Fatalf("error: %v", err)
	}

	fmt.Println("done.")
}
