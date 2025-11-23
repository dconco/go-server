package main

import (
	"context"
	"fmt"
	"time"
)

func worker(done chan bool, ctx context.Context, name string) {
	for i := range 5 {
		select {
			case <-time.After(500 * time.Millisecond):
				// Simulate a part of the work taking 500ms
				fmt.Printf("%s: Working part %d...\n", name, i)
			
			case <-ctx.Done():
				// This case runs if the main function cancels the context.
				fmt.Printf("%s: CANCELED! Stopping work early.\n", name)
				done <- true
				// return // Exit the Goroutine
		}
	}

	fmt.Printf("%s: Finished all parts.\n", name)
	done <- true
}


func mainContext() {
	// 1. Create a context that automatically cancels after 2 seconds.
	ctx, cancel := context.WithTimeout(context.Background(), 2 * time.Second)
	done := make(chan bool)

	defer cancel() // Always call cancel to free resources, even if the context finishes early.

	// 2. Start the worker, passing the context to it.
	go worker(done, ctx, "Job 1")

	<-done

	fmt.Println("Main: Exiting.")
}