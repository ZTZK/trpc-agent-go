//
// Tencent is pleased to support the open source community by making trpc-agent-go available.
//
// Copyright (C) 2025 Tencent.  All rights reserved.
//
// trpc-agent-go is licensed under the Apache License Version 2.0.
//
//

package openviking

import (
	"fmt"
	"strings"
	"time"

	"trpc.group/trpc-go/trpc-agent-go/memory"
)

// UserKeyToSessionID converts a memory.UserKey to a session ID.
func UserKeyToSessionID(key memory.UserKey) string {
	return fmt.Sprintf("%s_%s", key.AppName, key.UserID)
}

// SessionIDToUserKey converts a session ID back to a memory.UserKey.
func SessionIDToUserKey(sessionID string) (memory.UserKey, error) {
	parts := strings.SplitN(sessionID, "_", 2)
	if len(parts) != 2 {
		return memory.UserKey{}, fmt.Errorf("invalid session ID format: %s", sessionID)
	}
	return memory.UserKey{
		AppName: parts[0],
		UserID:  parts[1],
	}, nil
}

// EntryToMessage converts a memory.Entry to an OpenViking Message.
func EntryToMessage(entry *memory.Entry) Message {
	return Message{
		ID:      entry.ID,
		Role:    "assistant", // Memories are typically from the assistant
		Content: entry.Memory.Memory,
	}
}

// MessageToEntry converts an OpenViking Message to a memory.Entry.
func MessageToEntry(msg Message, userKey memory.UserKey) *memory.Entry {
	return &memory.Entry{
		ID:      msg.ID,
		AppName: userKey.AppName,
		UserID:  userKey.UserID,
		Memory: &memory.Memory{
			Memory: msg.Content,
		},
		CreatedAt: msg.CreatedAt,
	}
}

// EntryToResource converts a memory.Entry to an OpenViking Resource.
func EntryToResource(entry *memory.Entry) Resource {
	metadata := make(map[string]any)
	if entry.Memory.Topics != nil {
		metadata["topics"] = entry.Memory.Topics
	}
	if entry.Memory.Metadata != nil {
		for k, v := range entry.Memory.Metadata {
			metadata[k] = v
		}
	}
	metadata["app_name"] = entry.AppName
	metadata["user_id"] = entry.UserID

	return Resource{
		ID:        entry.ID,
		Path:      buildResourcePath(entry),
		Content:   entry.Memory.Memory,
		Metadata:  metadata,
		CreatedAt: entry.CreatedAt,
		UpdatedAt: time.Now(),
	}
}

// ResourceToEntry converts an OpenViking Resource to a memory.Entry.
func ResourceToEntry(resource Resource) *memory.Entry {
	var topics []string
	if t, ok := resource.Metadata["topics"].([]string); ok {
		topics = t
	}

	var appName, userID string
	if a, ok := resource.Metadata["app_name"].(string); ok {
		appName = a
	}
	if u, ok := resource.Metadata["user_id"].(string); ok {
		userID = u
	}

	// Extract other metadata
	meta := make(map[string]any)
	for k, v := range resource.Metadata {
		if k != "topics" && k != "app_name" && k != "user_id" {
			meta[k] = v
		}
	}

	return &memory.Entry{
		ID:      resource.ID,
		AppName: appName,
		UserID:  userID,
		Memory: &memory.Memory{
			Memory:   resource.Content,
			Topics:   topics,
			Metadata: meta,
		},
		CreatedAt: resource.CreatedAt,
	}
}

// RetrieveItemToEntry converts a RetrieveItem to a memory.Entry.
func RetrieveItemToEntry(item RetrieveItem) *memory.Entry {
	var topics []string
	if t, ok := item.Metadata["topics"].([]string); ok {
		topics = t
	}

	var appName, userID string
	if a, ok := item.Metadata["app_name"].(string); ok {
		appName = a
	}
	if u, ok := item.Metadata["user_id"].(string); ok {
		userID = u
	}

	return &memory.Entry{
		ID:      item.ID,
		AppName: appName,
		UserID:  userID,
		Memory: &memory.Memory{
			Memory: item.Content,
			Topics: topics,
		},
	}
}

// buildResourcePath builds a resource path from a memory entry.
func buildResourcePath(entry *memory.Entry) string {
	return fmt.Sprintf("/memories/%s/%s/%s", entry.AppName, entry.UserID, entry.ID)
}

// ParseResourcePath parses a resource path and extracts app name, user ID, and entry ID.
func ParseResourcePath(path string) (appName, userID, entryID string, err error) {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 4 || parts[0] != "memories" {
		return "", "", "", fmt.Errorf("invalid resource path: %s", path)
	}
	return parts[1], parts[2], parts[3], nil
}

// SessionToEntries converts a Session to a list of memory entries.
func SessionToEntries(session *Session) []*memory.Entry {
	userKey, err := SessionIDToUserKey(session.ID)
	if err != nil {
		// If we can't parse the session ID, return empty list
		return nil
	}

	entries := make([]*memory.Entry, 0, len(session.Messages))
	for _, msg := range session.Messages {
		entry := MessageToEntry(msg, userKey)
		entries = append(entries, entry)
	}
	return entries
}

// ContextToEntries converts a Context to a list of memory entries.
func ContextToEntries(ctx *Context, userKey memory.UserKey) []*memory.Entry {
	entries := make([]*memory.Entry, 0, len(ctx.Messages))
	for _, msg := range ctx.Messages {
		entry := MessageToEntry(msg, userKey)
		entries = append(entries, entry)
	}
	return entries
}
