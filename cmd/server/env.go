package main

import (
    "fmt"
    "os"
)

func bind() string {
    if os.Getenv("RAFTKV_DOCKER") == "1" {
        return "0.0.0.0"
    }
    return "127.0.0.1"
}

func host(id int) string {
    if os.Getenv("RAFTKV_DOCKER") == "1" {
        return fmt.Sprintf("node%d", id)
    }
    return "127.0.0.1"
}
