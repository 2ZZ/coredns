package cache

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/miekg/dns"
)

// CacheEntry represents a cached DNS entry for JSON serialization
type CacheEntry struct {
	Name      string    `json:"name"`
	QType     string    `json:"qtype"`
	Rcode     string    `json:"rcode"`
	TTL       int       `json:"ttl"`
	Stored    time.Time `json:"stored"`
	Answer    []string  `json:"answer,omitempty"`
	Authority []string  `json:"authority,omitempty"`
	Additional []string `json:"additional,omitempty"`
}

// CacheStats represents cache statistics
type CacheStats struct {
	PositiveEntries int `json:"positive_entries"`
	NegativeEntries int `json:"negative_entries"`
	TotalEntries    int `json:"total_entries"`
}

// HandleStats returns cache statistics as HTTP handler
func (c *Cache) HandleStats() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		c.handleStats(w, r)
	}
}

// HandleEntries returns cache entries as HTTP handler
func (c *Cache) HandleEntries() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		c.handleEntries(w, r)
	}
}

func (c *Cache) handleStats(w http.ResponseWriter, r *http.Request) {
	stats := CacheStats{
		PositiveEntries: c.pcache.Len(),
		NegativeEntries: c.ncache.Len(),
		TotalEntries:    c.pcache.Len() + c.ncache.Len(),
	}
	json.NewEncoder(w).Encode(stats)
}

func (c *Cache) handleEntries(w http.ResponseWriter, r *http.Request) {
	entries := []CacheEntry{}
	now := c.now()

	// Walk positive cache
	c.pcache.Walk(func(items map[uint64]any, key uint64) bool {
		if item, ok := items[key].(*item); ok {
			entry := CacheEntry{
				Name:   item.Name,
				QType:  dns.TypeToString[item.QType],
				Rcode:  dns.RcodeToString[item.Rcode],
				TTL:    item.ttl(now),
				Stored: item.stored,
			}
			for _, rr := range item.Answer {
				entry.Answer = append(entry.Answer, rr.String())
			}
			for _, rr := range item.Ns {
				entry.Authority = append(entry.Authority, rr.String())
			}
			for _, rr := range item.Extra {
				entry.Additional = append(entry.Additional, rr.String())
			}
			entries = append(entries, entry)
		}
		return true
	})

	// Walk negative cache
	c.ncache.Walk(func(items map[uint64]any, key uint64) bool {
		if item, ok := items[key].(*item); ok {
			entry := CacheEntry{
				Name:   item.Name,
				QType:  dns.TypeToString[item.QType],
				Rcode:  dns.RcodeToString[item.Rcode],
				TTL:    item.ttl(now),
				Stored: item.stored,
			}
			entries = append(entries, entry)
		}
		return true
	})

	json.NewEncoder(w).Encode(entries)
}