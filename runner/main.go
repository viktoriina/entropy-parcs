package main

import (
	"crypto/rand"
	"log"
	"math"
	"os"
	"strconv"

	"github.com/lionell/parcs/go/parcs"
)

type EntropyRunner struct {
	*parcs.Runner
}

func (r *EntropyRunner) Run() {
	log.Println("ENTROPY RUNNER: receiving data size...")
	size, err := strconv.Atoi(os.Getenv("SIZE"))
	if err != nil {
		log.Fatalf("Failed to parse SIZE: %v", err)
	}

	log.Println("ENTROPY RUNNER: receiving amount of workers...")
	workers, err := strconv.Atoi(os.Getenv("WORKERS"))
	if err != nil {
		log.Fatalf("Failed to parse WORKERS: %v", err)
	}

	log.Println("ENTROPY RUNNER: generating random data...")
	data := make([]byte, size)
	if _, err := rand.Read(data); err != nil {
		log.Fatalf("Failed to generate random data: %v", err)
	}

	log.Println("ENTROPY RUNNER: starting tasks...")
	image := os.Getenv("SERVICE_IMAGE")
	tasks := make([]*parcs.Task, workers)
	for i := 0; i < workers; i++ {
		tasks[i], err = r.Start(image)
		if err != nil {
			log.Fatalf("Failed to start task %d: %v", i, err)
		}
	}

	log.Println("ENTROPY RUNNER: distributing chunks to tasks...")
	chunkSize := (size + workers - 1) / workers
	for i, task := range tasks {
		start := i * chunkSize
		end := start + chunkSize
		if end > size {
			end = size
		}

		if err := task.Send(data[start:end]); err != nil {
			log.Fatalf("Failed to send chunk %d: %v", i, err)
		}
	}

	var totalFreq [256]uint64

	log.Println("ENTROPY RUNNER: receiving partial frequency maps...")
	for i, task := range tasks {
		var freq [256]uint64
		if err := task.Recv(&freq); err != nil {
			log.Fatalf("Failed to receive freq %d: %v", i, err)
		}

		for b := 0; b < 256; b++ {
			totalFreq[b] += freq[b]
		}

		task.Shutdown()
	}

	var entropy float64
	totalCount := float64(size)

	log.Println("ENTROPY RUNNER: accumulating final entropy...")
	for _, count := range totalFreq {
		if count == 0 {
			continue
		}
		p := float64(count) / totalCount
		entropy -= p * math.Log2(p)
	}

	log.Printf("ENTROPY: final entropy: %.6f bits", entropy)
}

func main() {
	parcs.Exec(&EntropyRunner{parcs.DefaultRunner()})
}
