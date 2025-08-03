# 🔍 Go Port Scanner

A simple, fast, and extensible port scanner built with Go. Supports scanning both TCP and UDP ports with optional output to a file and full command-line control.

---

## 🚀 Features

- ✅ **TCP port scanning** with configurable timeout
- ✅ **UDP port scanning** with basic probing (`ping` payload)
- ✅ **Concurrent scanning** using goroutines for high speed
- ✅ **Command-line flags** to customize:
  - Target host
  - Start and end port range
  - Timeout duration
  - Scan mode (`tcp` or `udp`)
  - Output to a text file
- ✅ **Thread-safe file logging** of scan results

---

## 📦 Usage

### ▶️ Run the scanner:

```bash
go run scanner.go -host 8.8.8.8 -start 53 -end 53 -mode udp

```
