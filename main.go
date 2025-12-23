package main

import (
	"log"
	"sync"
)

func main() {
	fs := &FileService{
		files: make(map[string]*FileMetadata),
		mu:    sync.RWMutex{},
	}
	server := NewServer(fs)
	if err := server.Echo.Start(":8080"); err != nil {
		log.Fatalf("Could not start server: %v", err)
	}
}
