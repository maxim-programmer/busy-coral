package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	logPath := flag.String("log", "uptime.bin", "Path to binary log file")
	flag.Parse()

	data, err := os.ReadFile(*logPath)
	if err != nil {
		fmt.Println("No downtime records found or file missing.")
		return
	}

	if len(data) == 0 {
		fmt.Println("No downtime records found. Server has been 100% up.")
		return
	}

	fmt.Println("--- DOWNTIME HISTORY ---")
	for i := 0; i < len(data); i += 24 {
		start := int64(binary.LittleEndian.Uint64(data[i : i+8]))
		end := int64(binary.LittleEndian.Uint64(data[i+8 : i+16]))
		dur := binary.LittleEndian.Uint64(data[i+16 : i+24])

		fmt.Printf("DOWN: %s -> %s (duration: %v)\n",
			time.Unix(start, 0).Format("2006-01-02 15:04:05"),
			time.Unix(end, 0).Format("15:04:05"),
			time.Duration(dur)*time.Second,
		)
	}
	fmt.Println("------------------------")
}