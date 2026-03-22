package main

import (
	"log"

	"github.com/florianl/go-nfqueue"
)

func main() {
	cfg := nfqueue.Config{
		NfQueue:      0,
		MaxPacketLen: 0xFFFF,
		MaxQueueLen:  100,
	}

	q, err := nfqueue.Open(&cfg)
	if err != nil {
		log.Fatal("Failed to open nfqueue: ", err)
	}
	defer q.Close()

	log.Println("NFQUEUE started on queue 0")
}
