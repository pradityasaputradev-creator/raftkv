package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"raftkv/internal/transport"
)

func main() {
	a := os.Args[1:]
	if !(len(a) == 3 && a[0] == "put" || len(a) == 2 && (a[0] == "get" || a[0] == "del")) {
		fmt.Println("pakai: put <key> <value> | get <key> | del <key>")
		return
	}
	cmd := transport.Command{Op: a[0], Key: a[1]}
	if a[0] == "put" {
		cmd.Value = a[2]
	}
	body, _ := json.Marshal(cmd)
	client := http.Client{Timeout: 3 * time.Second}

	for round := 0; round < 5; round++ {
		for port := 8001; port <= 8003; port++ {
			res, err := client.Post(fmt.Sprintf("http://127.0.0.1:%d", port), "application/json", bytes.NewReader(body))
			if os.IsTimeout(err) {
				fmt.Println("timeout, hasilnya belum pasti")
				return
			}
			if err != nil {
				continue // node mati, coba yang lain
			}
			out, _ := io.ReadAll(res.Body)
			res.Body.Close()
			if res.StatusCode == http.StatusMisdirectedRequest {
				continue
			}
			if res.StatusCode != http.StatusOK {
				fmt.Print(string(out))
				return
			}
			var r transport.Result
			json.Unmarshal(out, &r)
			switch {
			case a[0] != "get":
				fmt.Println("OK")
			case r.Found:
				fmt.Println(r.Value)
			default:
				fmt.Println("(tidak ada)")
			}
			return
		}
		time.Sleep(300 * time.Millisecond)
	}
	fmt.Println("leader tidak ditemukan")
}
