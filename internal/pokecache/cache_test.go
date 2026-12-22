package pokecache

import (
	"bytes"
	"testing"
	"time"
)

type testSuit struct {
	input    map[string]cacheEntry
	expected map[string]cacheEntry
}

func TestAddKeyInCacheStruct(t *testing.T) {
	suits := []testSuit{
		{
			input: map[string]cacheEntry{
				"https://pokeapi.co/api/v2/pokemon/1": {
					value: []byte("charmander"),
				},
				"https://pokeapi.co/api/v2/pokemon/4": {
					value: []byte("bulbasaur"),
				},
			},
			expected: map[string]cacheEntry{
				"https://pokeapi.co/api/v2/pokemon/1": {
					value: []byte("charmander"),
				},
				"https://pokeapi.co/api/v2/pokemon/4": {
					value: []byte("bulbasaur"),
				},
			},
		},
	}

	for _, suit := range suits {
		cache := NewCache(5 * time.Second)

		for key, entry := range suit.input {
			cache.AddKey(key, entry.value)
		}

		for key, want := range suit.expected {
			got, ok := cache.Get(key)
			if !ok {
				t.Errorf("expected key %v to exist in cache", key)
				continue
			}
			if !bytes.Equal(got, want.value) {
				t.Errorf("for key %v: expected %v, got %v", key, want.value, got)
			}
		}
	}
}

func TestGetInCacheStruct(t *testing.T) {
	const interval = 10 * time.Millisecond
	const waitTime = interval + 15*time.Millisecond

	suits := []testSuit{
		{
			input: map[string]cacheEntry{
				"https://pokeapi.co/api/v2/pokemon/7": {
					value: []byte("squirtle"),
				},
			},
		},
		{
			input: map[string]cacheEntry{
				"existente": {
					value: []byte("dados"),
				},
			},
		},
	}

	for _, suit := range suits {
		cache := NewCache(interval)

		for key, entry := range suit.input {
			cache.AddKey(key, entry.value)
		}

		for key, entry := range suit.input {
			got, ok := cache.Get(key)
			if !ok {
				t.Errorf("for key %v: expected ok=true before expiration, got ok=false", key)
				continue
			}
			if !bytes.Equal(got, entry.value) {
				t.Errorf("for key %v: expected %v, got %v", key, entry.value, got)
			}
		}

		// Espera passar o intervalo para o reapLoop remover as entradas
		time.Sleep(waitTime)

		for key := range suit.input {
			got, ok := cache.Get(key)
			if ok {
				t.Errorf("for key %v: expected ok=false after expiration, got ok=true", key)
			}
			if got != nil {
				t.Errorf("for key %v: expected nil after expiration, got %v", key, got)
			}
		}
	}
}
