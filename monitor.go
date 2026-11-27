package main

import (
	"encoding/binary"
	"flag"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Record struct {
	Start uint64
	End   uint64
	Dur   uint64
}

func writeRecord(f *os.File, r Record) {
	buf := make([]byte, 24)
	binary.LittleEndian.PutUint64(buf[0:], r.Start)
	binary.LittleEndian.PutUint64(buf[8:], r.End)
	binary.LittleEndian.PutUint64(buf[16:], r.Dur)
	f.Write(buf)
	f.Sync()
}

func saveLastSeen(path string, t time.Time) {
	os.WriteFile(path, []byte(strconv.FormatInt(t.Unix(), 10)), 0644)
}

func readLastSeen(path string) int64 {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	val, _ := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	return val
}

func check(addr string, timeout time.Duration) bool {
	conn, err := net.DialTimeout("tcp", addr, timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func main() {
	// Флаги командной строки
	addr := flag.String("addr", "", "Address to check (e.g., 45.142.105.41:443)")
	logPath := flag.String("log", "uptime.bin", "Path to binary log file")
	statePath := flag.String("state", "last_seen.txt", "Path to state file")
	intervalSec := flag.Int("interval", 60, "Check interval in seconds")
	timeoutSec := flag.Int("timeout", 5, "Connection timeout in seconds")
	flag.Parse()

	if *addr == "" {
		fmt.Println("Error: -addr is required. Example: ./monitor -addr 1.2.3.4:443")
		os.Exit(1)
	}

	// Убедимся, что директории для файлов существуют
	os.MkdirAll(filepath.Dir(*logPath), 0755)
	os.MkdirAll(filepath.Dir(*statePath), 0755)

	f, err := os.OpenFile(*logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Cannot open log file:", err)
		os.Exit(1)
	}
	defer f.Close()

	// Проверка простоя при старте
	lastSeen := readLastSeen(*statePath)
	now := time.Now().Unix()
	
	// Если прошло больше, чем 2 интервала + запас, значит сервер лежал
	if lastSeen > 0 && now-lastSeen > int64(*intervalSec*2+10) {
		dur := uint64(now - lastSeen)
		fmt.Printf("[%s] Detected downtime from previous crash: %v\n", time.Now().Format(time.RFC3339), time.Duration(dur)*time.Second)
		writeRecord(f, Record{
			Start: uint64(lastSeen),
			End:   uint64(now),
			Dur:   dur,
		})
	}
	saveLastSeen(*statePath, time.Now())

	var downSince time.Time
	isDown := false
	timeout := time.Duration(*timeoutSec) * time.Second

	fmt.Printf("Monitoring %s every %ds...\n", *addr, *intervalSec)

	for {
		currTime := time.Now()
		if !check(*addr, timeout) {
			if !isDown {
				fmt.Printf("[%s] Server is DOWN\n", currTime.Format(time.RFC3339))
				downSince = currTime
				isDown = true
			}
		} else {
			if isDown {
				dur := uint64(currTime.Sub(downSince).Seconds())
				fmt.Printf("[%s] Server is UP (downtime: %v)\n", currTime.Format(time.RFC3339), time.Duration(dur)*time.Second)
				writeRecord(f, Record{
					Start: uint64(downSince.Unix()),
					End:   uint64(currTime.Unix()),
					Dur:   dur,
				})
				isDown = false
			}
		}
		
		saveLastSeen(*statePath, currTime)
		time.Sleep(time.Duration(*intervalSec) * time.Second)
	}
}
