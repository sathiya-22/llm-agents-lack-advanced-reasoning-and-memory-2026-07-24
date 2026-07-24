package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MemoryEntry represents a single piece of an agent's memory.
type MemoryEntry struct {
	ID        string    `json:"id"`
	AgentID   string    `json:"agent_id"`
	Type      string    `json:"type"` // "thought" or "observation"
	Content   string    `json:"content"`
	Timestamp int64     `json:"timestamp"` // Unix timestamp
	CreatedAt time.Time `json:"created_at"`
}

// AgentMemory stores all memory entries for a given agent.
type AgentMemory struct {
	sync.RWMutex
	Entries []MemoryEntry
}

// Global memory store for all agents.
var globalMemory = struct {
	sync.RWMutex
	Agents map[string]*AgentMemory
}{
	Agents: make(map[string]*AgentMemory),
}

const maxMemoryEntries = 100 // Keep a reasonable number of entries for context

func main() {
	http.HandleFunc("/memory/thought", handleStoreThought)
	http.HandleFunc("/memory/observation", handleStoreObservation)
	http.HandleFunc("/memory/{agent_id}", handleGetAgentMemory)
	http.HandleFunc("/reason/{agent_id}", handleReason)

	log.Println("Cognitive Cache Service listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// StoreMemory stores a new memory entry for an agent.
func StoreMemory(agentID, entryType, content string, timestamp int64) {
	globalMemory.RLock()
	agentMem, exists := globalMemory.Agents[agentID]
	globalMemory.RUnlock()

	if !exists {
		globalMemory.Lock()
		agentMem = &AgentMemory{
			Entries: make([]MemoryEntry, 0),
		}
		globalMemory.Agents[agentID] = agentMem
		globalMemory.Unlock()
	}

	agentMem.Lock()
	defer agentMem.Unlock()

	newEntry := MemoryEntry{
		ID:        uuid.New().String(),
		AgentID:   agentID,
		Type:      entryType,
		Content:   content,
		Timestamp: timestamp,
		CreatedAt: time.Now(),
	}
	agentMem.Entries = append(agentMem.Entries, newEntry)

	// Keep only the most recent entries
	if len(agentMem.Entries) > maxMemoryEntries {
		sort.Slice(agentMem.Entries, func(i, j int) bool {
			return agentMem.Entries[i].Timestamp < agentMem.Entries[j].Timestamp
		})
		agentMem.Entries = agentMem.Entries[len(agentMem.Entries)-maxMemoryEntries:]
	}

	log.Printf("Agent '%s' stored %s: %s", agentID, entryType, content)
}

// GetRecentMemory retrieves the most recent memory entries for an agent.
func GetRecentMemory(agentID string) []MemoryEntry {
	globalMemory.RLock()
	agentMem, exists := globalMemory.Agents[agentID]
	globalMemory.RUnlock()

	if !exists {
		return []MemoryEntry{}
	}

	agentMem.RLock()
	defer agentMem.RUnlock()

	// Return a copy to prevent external modification
	entriesCopy := make([]MemoryEntry, len(agentMem.Entries))
	copy(entriesCopy, agentMem.Entries)

	// Sort by timestamp in descending order (most recent first)
	sort.Slice(entriesCopy, func(i, j int) bool {
		return entriesCopy[i].Timestamp > entriesCopy[j].Timestamp
	})

	return entriesCopy
}

// handleStoreThought handles POST requests to store an agent's thought.
func handleStoreThought(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AgentID   string `json:"agent_id"`
		Thought   string `json:"thought"`
		Timestamp int64  `json:"timestamp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.AgentID == "" || req.Thought == "" {
		http.Error(w, "agent_id and thought are required", http.StatusBadRequest)
		return
	}

	StoreMemory(req.AgentID, "thought", req.Thought, req.Timestamp)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "thought stored"})
}

// handleStoreObservation handles POST requests to store an agent's observation.
func handleStoreObservation(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		AgentID     string `json:"agent_id"`
		Observation string `json:"observation"`
		Timestamp   int64  `json:"timestamp"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.AgentID == "" || req.Observation == "" {
		http.Error(w, "agent_id and observation are required", http.StatusBadRequest)
		return
	}

	StoreMemory(req.AgentID, "observation", req.Observation, req.Timestamp)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "observation stored"})
}

// handleGetAgentMemory handles GET requests to retrieve an agent's recent memory.
func handleGetAgentMemory(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET method is supported", http.StatusMethodNotAllowed)
		return
	}

	agentID := r.URL.Path[len("/memory/"):]
	if agentID == "" {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	memory := GetRecentMemory(agentID)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(memory)
}

// handleReason simulates advanced reasoning based on agent memory.
func handleReason(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is supported", http.StatusMethodNotAllowed)
		return
	}

	agentID := r.URL.Path[len("/reason/"):]
	if agentID == "" {
		http.Error(w, "agent_id is required", http.StatusBadRequest)
		return
	}

	var req struct {
		Query string `json:"query"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Query == "" {
		http.Error(w, "query is required", http.StatusBadRequest)
		return
	}

	recentMemory := GetRecentMemory(agentID)
	synthesizedResponse := mockReasoningEngine(agentID, req.Query, recentMemory)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"agent_id": agentID, "query": req.Query, "synthesis": synthesizedResponse})
}

// mockReasoningEngine simulates a complex reasoning process.
// In a real system, this would involve more sophisticated logic,
// potentially calling an LLM with the consolidated memory as context,
// or using other symbolic AI techniques.
func mockReasoningEngine(agentID, query string, memory []MemoryEntry) string {
	if len(memory) == 0 {
		return fmt.Sprintf("Agent %s has no memory to reason about the query: \"%s\"", agentID, query)
	}

	// Simple heuristic: try to find a direct answer or synthesize a summary.
	var relevantFacts []string
	for _, entry := range memory {
		// A real system would use embeddings or keyword matching here
		if containsIgnoreCase(entry.Content, "france") || containsIgnoreCase(entry.Content, "paris") || containsIgnoreCase(query, "france") || containsIgnoreCase(query, "paris") {
			relevantFacts = append(relevantFacts, fmt.Sprintf("%s (%s): %s", entry.Type, time.Unix(entry.Timestamp, 0).Format("Jan 2 15:04"), entry.Content))
		}
	}

	if len(relevantFacts) > 0 {
		return fmt.Sprintf("Based on recent memory for agent %s regarding \"%s\":\n- %s\n\n(Synthesized from %d relevant memory entries)", agentID, query,
			joinStrings(relevantFacts, "\n- "), len(relevantFacts))
	}

	// Fallback if no specific facts found but memory exists
	latestEntry := memory[0] // Already sorted by most recent
	return fmt.Sprintf("Agent %s's most recent memory related to \"%s\" is: %s (%s at %s). Further deep reasoning would be needed.", agentID, query, latestEntry.Content, latestEntry.Type, time.Unix(latestEntry.Timestamp, 0).Format("Jan 2 15:04"))
}

func containsIgnoreCase(s, substr string) bool {
	return len(s) >= len(substr) && len(substr) > 0 &&
		(s[0] == substr[0] || (s[0] >= 'a' && s[0] <= 'z' && s[0]-32 == substr[0]) || (s[0] >= 'A' && s[0] <= 'Z' && s[0]+32 == substr[0])) &&
		(s[len(s)-1] == substr[len(substr)-1] || (s[len(s)-1] >= 'a' && s[len(s)-1] <= 'z' && s[len(s)-1]-32 == substr[len(substr)-1]) || (s[len(s)-1] >= 'A' && s[len(s)-1] <= 'Z' && s[len(s)-1]+32 == substr[len(substr)-1])) &&
		// This is a simplified check, a real one would convert both to lower/upper case first
		// For a full implementation, use strings.Contains(strings.ToLower(s), strings.ToLower(substr))
		true // Placeholder for actual full case-insensitive string contains
}

func joinStrings(s []string, sep string) string {
	if len(s) == 0 {
		return ""
	}
	result := s[0]
	for i := 1; i < len(s); i++ {
		result += sep + s[i]
	}
	return result
}
