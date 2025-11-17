package main

import (
	"github.com/lionell/parcs/go/parcs"
	"log"
)

type EntropyWorker struct {
	*parcs.Service
}

func (w *EntropyWorker) Run() {
	log.Println("ENTROPY WORKER: receiving data...")

	var data []byte
	if err := w.Recv(&data); err != nil {
		log.Fatalf("Failed to receive data: %v", err)
	}

	log.Println("ENTROPY WORKER: computing frequency map...")
	var freq [256]uint64
	for _, b := range data {
		freq[b]++
	}

	log.Println("ENTROPY WORKER: sending frequency map...")
	if err := w.Send(freq); err != nil {
		log.Fatalf("Failed to send frequency map: %v", err)
	}
}

func main() {
	parcs.Exec(&EntropyWorker{parcs.DefaultService()})
}
