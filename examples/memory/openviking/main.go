//
// Tencent is pleased to support the open source community by making trpc-agent-go available.
//
// Copyright (C) 2025 Tencent.  All rights reserved.
//
// trpc-agent-go is licensed under the Apache License Version 2.0.
//
//

// Package main demonstrates how to use OpenViking as the memory backend for trpc-agent-go.
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"trpc.group/trpc-go/trpc-agent-go/agent/llmagent"
	"trpc.group/trpc-go/trpc-agent-go/memory/openviking"
	"trpc.group/trpc-go/trpc-agent-go/model"
	"trpc.group/trpc-go/trpc-agent-go/model/openai"
	"trpc.group/trpc-go/trpc-agent-go/runner"
)

func main() {
	ctx := context.Background()

	// Get OpenViking endpoint from environment or use default
	ovEndpoint := os.Getenv("OPENVIKING_ENDPOINT")
	if ovEndpoint == "" {
		ovEndpoint = "http://localhost:8080"
	}

	// Create OpenViking memory service
	memoryService, err := openviking.NewService(
		openviking.WithEndpoint(ovEndpoint),
		openviking.WithAPIKey(os.Getenv("OPENVIKING_API_KEY")),
		openviking.WithUseSession(false), // Use resource-based storage
	)
	if err != nil {
		log.Fatalf("Failed to create OpenViking memory service: %v", err)
	}

	// Create LLM model
	apiKey := os.Getenv("OPENAI_API_KEY")
	if apiKey == "" {
		log.Fatal("OPENAI_API_KEY environment variable is required")
	}

	llmModel := openai.New("gpt-4o-mini",
		openai.WithAPIKey(apiKey),
	)

	// Create LLM agent with OpenViking memory
	agent := llmagent.New("assistant",
		llmagent.WithModel(llmModel),
		llmagent.WithMemoryService(memoryService),
		llmagent.WithInstruction("You are a helpful assistant with memory capabilities."),
	)

	// Create runner with OpenViking memory
	r := runner.NewRunner("openviking-memory-example", agent,
		runner.WithMemoryService(memoryService),
	)

	// Example 1: Have a conversation that will be stored in memory
	fmt.Println("=== Example 1: Storing memories ===")
	userID := "user-001"
	sessionID := "session-001"

	// First interaction
	fmt.Println("\nUser: My name is Alice and I like coffee.")
	events, err := r.Run(ctx, userID, sessionID,
		model.NewUserMessage("My name is Alice and I like coffee."),
	)
	if err != nil {
		log.Printf("Error in first interaction: %v", err)
	} else {
		printResponse(events)
	}

	// Second interaction - referencing previous memory
	fmt.Println("\nUser: What do I like to drink?")
	events, err = r.Run(ctx, userID, sessionID,
		model.NewUserMessage("What do I like to drink?"),
	)
	if err != nil {
		log.Printf("Error in second interaction: %v", err)
	} else {
		printResponse(events)
	}

	// Example 2: Direct memory operations
	fmt.Println("\n=== Example 2: Direct memory operations ===")

	// Add a memory directly
	userKey := runner.UserKey{
		AppName: "openviking-memory-example",
		UserID:  userID,
	}

	err = memoryService.AddMemory(ctx, userKey,
		"Alice works as a software engineer at a tech company.",
		[]string{"work", "career"},
	)
	if err != nil {
		log.Printf("Error adding memory: %v", err)
	} else {
		fmt.Println("Successfully added memory about work")
	}

	// Search memories
	entries, err := memoryService.SearchMemories(ctx, userKey, "What does Alice do for work?")
	if err != nil {
		log.Printf("Error searching memories: %v", err)
	} else {
		fmt.Printf("\nFound %d memories:\n", len(entries))
		for i, entry := range entries {
			fmt.Printf("%d. %s\n", i+1, entry.Memory.Memory)
		}
	}

	// Example 3: Using memory tools
	fmt.Println("\n=== Example 3: Agent using memory tools ===")

	events, err = r.Run(ctx, userID, "session-002",
		model.NewUserMessage("Please remember that my favorite color is blue."),
	)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		printResponse(events)
	}

	// Query the stored memory
	events, err = r.Run(ctx, userID, "session-003",
		model.NewUserMessage("What is my favorite color?"),
	)
	if err != nil {
		log.Printf("Error: %v", err)
	} else {
		printResponse(events)
	}

	fmt.Println("\n=== Example completed ===")
}

// printResponse prints the agent's response from the event channel.
func printResponse(events <-chan *event.Event) {
	for evt := range events {
		if evt.Response != nil && len(evt.Response.Choices) > 0 {
			fmt.Printf("Assistant: %s\n", evt.Response.Choices[0].Delta.Content)
		}
	}
}
