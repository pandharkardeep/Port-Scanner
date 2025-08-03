package main

import (
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"
	"time"
)

var outputFile *os.File
var mu sync.Mutex // for safe concurrent writes to file

func logResult(format string, a ...any) {
	mu.Lock()
	defer mu.Unlock()
	line := fmt.Sprintf(format, a...)
	fmt.Print(line)
	if outputFile != nil {
		outputFile.WriteString(line)
	}
}

func scanTCP(host string, port int, timeout time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()
	address := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.DialTimeout("tcp", address, timeout)
	if err == nil {
		logResult("TCP Port %d is OPEN\n", port)
		conn.Close()
	}
}

func scanUDP(host string, port int, timeout time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()
	address := net.JoinHostPort(host, strconv.Itoa(port))
	conn, err := net.Dial("udp", address)
	if err != nil {
		return
	}
	defer conn.Close()

	conn.SetDeadline(time.Now().Add(timeout))
	_, err = conn.Write([]byte("ping")) // send something
	if err != nil {
		return
	}

	buffer := make([]byte, 1024)
	_, err = conn.Read(buffer)
	if err == nil {
		logResult("UDP Port %d is OPEN (response received)\n", port)
	} else {
		logResult("UDP Port %d is UNKNOWN or FILTERED (no response)\n", port)
	}
}

func main() {
	// Command-line flags
	host := flag.String("host", "localhost", "Host to scan")
	startPort := flag.Int("start", 1, "Starting port")
	endPort := flag.Int("end", 1024, "Ending port")
	timeout := flag.Int("timeout", 500, "Timeout in milliseconds")
	mode := flag.String("mode", "tcp", "Scan mode: tcp or udp")
	out := flag.String("out", "", "Output file (optional)")
	flag.Parse()

	// Open output file if specified
	if *out != "" {
		var err error
		outputFile, err = os.Create(*out)
		if err != nil {
			fmt.Println("Failed to create output file:", err)
			return
		}
		defer outputFile.Close()
	}

	logResult("🔍 Scanning %s ports %d to %d using %s...\n", *host, *startPort, *endPort, *mode)

	var wg sync.WaitGroup
	for port := *startPort; port <= *endPort; port++ {
		wg.Add(1)
		if *mode == "udp" {
			go scanUDP(*host, port, time.Duration(*timeout)*time.Millisecond, &wg)
		} else {
			go scanTCP(*host, port, time.Duration(*timeout)*time.Millisecond, &wg)
		}
	}
	wg.Wait()

	logResult("✅ Scan complete.\n")
}
