package traffic

import (
	"slices"
	"strings"
	"sync"
)

type History struct {
	mu      sync.RWMutex
	entries []TrafficEntry
}

func (h *History) Add(entry TrafficEntry) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entries = append(h.entries, entry)
}

func (h *History) All() []TrafficEntry {
	h.mu.RLock()
	defer h.mu.RUnlock()
	entries := make([]TrafficEntry, len(h.entries))
	copy(entries, h.entries)
	return entries
}

func (h *History) GetByID(id string) (TrafficEntry, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, entry := range h.entries {
		if entry.ID == id {
			return entry, true
		}
	}
	return TrafficEntry{}, false
}

func (h *History) Paginated(limit, offset int) []TrafficEntry {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if offset >= len(h.entries) {
		return []TrafficEntry{}
	}
	end := offset + limit
	if end > len(h.entries) {
		end = len(h.entries)
	}
	entries := make([]TrafficEntry, end-offset)
	copy(entries, h.entries[offset:end])
	return entries
}

func (h *History) PaginatedByMethod(method string, limit, offset int) []TrafficEntry {
	h.mu.RLock()
	defer h.mu.RUnlock()
	matchingMethod := []TrafficEntry{}
	for _, entry := range h.entries {
		if strings.EqualFold(entry.Request.Method, method) {
			matchingMethod = append(matchingMethod, entry)
		}
	}

	if offset >= len(matchingMethod) {
		return []TrafficEntry{}
	}
	end := offset + limit
	if end > len(matchingMethod) {
		end = len(matchingMethod)
	}
	entries := make([]TrafficEntry, end-offset)
	copy(entries, matchingMethod[offset:end])
	return entries
}

func (h *History) PaginatedByURL(url string, limit int, offset int) []TrafficEntry {
	h.mu.RLock()
	defer h.mu.RUnlock()
	matchingURL := []TrafficEntry{}
	for _, entry := range h.entries {
		if strings.Contains(strings.ToLower(entry.Request.URL), strings.ToLower(url)) {
			matchingURL = append(matchingURL, entry)
		}
	}
	if offset >= len(matchingURL) {
		return []TrafficEntry{}
	}
	end := offset + limit
	if end > len(matchingURL) {
		end = len(matchingURL)
	}
	entries := make([]TrafficEntry, end-offset)
	copy(entries, matchingURL[offset:end])
	return entries
}

func (h *History) PaginatedFiltered(method string, url string, limit int, offset int) []TrafficEntry {
	h.mu.RLock()
	defer h.mu.RUnlock()

	matchingEntries := []TrafficEntry{}

	for _, entry := range h.entries {
		matchesMethod := method == "" || strings.EqualFold(entry.Request.Method, method)

		matchesURL := url == "" || strings.Contains(
			strings.ToLower(entry.Request.URL),
			strings.ToLower(url),
		)

		if matchesMethod && matchesURL {
			matchingEntries = append(matchingEntries, entry)
		}
	}
	if offset >= len(matchingEntries) {
		return []TrafficEntry{}
	}
	end := offset + limit
	if end > len(matchingEntries) {
		end = len(matchingEntries)
	}
	entries := make([]TrafficEntry, end-offset)
	copy(entries, matchingEntries[offset:end])
	return entries
}

func (h *History) DeleteByID(id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	for i, entry := range h.entries {
		if strings.EqualFold(entry.ID, id) {
			h.entries = slices.Delete(h.entries, i, i+1)
			return true
		}
	}
	return false
}

func (h *History) Clear() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.entries = nil
}
