package pokecache

import (
	"bytes"
	"testing"
)

type testSuit struct {
	input    map[string][]byte
	expected map[string][]byte
}

func TestAddKeyInCacheStruct(t *testing.T) {
	suits := []testSuit{
		{
			input: map[string][]byte{
				"https://pokeapi.co/api/v2/pokemon/1": []byte("bulbasaur"),
				"https://pokeapi.co/api/v2/pokemon/4": []byte("charmander"),
			},
			expected: map[string][]byte{
				"https://pokeapi.co/api/v2/pokemon/1": []byte("bulbasaur"),
				"https://pokeapi.co/api/v2/pokemon/4": []byte("charmander"),
			},
		},
		{
			input: map[string][]byte{
				"": {},
			},
			expected: map[string][]byte{
				"": {},
			},
		},
	}

	for _, suit := range suits {
		cache := NewCache()

		for key, val := range suit.input {
			cache.AddKey(key, val)
		}

		for key, want := range suit.expected {
			got, ok := cache.content[key]
			if !ok {
				t.Errorf("expected key %q to exist in cache", key)
				continue
			}
			if !bytes.Equal(got, want) {
				t.Errorf("for key %q: expected %q, got %q", key, want, got)
			}
		}
	}
}

func TestGetInCacheStruct(t *testing.T) {
	suits := []testSuit{
		{
			input: map[string][]byte{
				"https://pokeapi.co/api/v2/pokemon/7": []byte("squirtle"),
			},
			expected: map[string][]byte{
				"https://pokeapi.co/api/v2/pokemon/7": []byte("squirtle"),
			},
		},
		{
			input: map[string][]byte{
				"existente": []byte("dados"),
			},
			expected: map[string][]byte{
				"inexistente": nil,
			},
		},
	}

	for _, suit := range suits {
		cache := NewCache()

		for key, val := range suit.input {
			cache.AddKey(key, val)
		}

		for key, want := range suit.expected {
			got, ok := cache.Get(key)
			if want == nil {
				if ok {
					t.Errorf("for key %q: expected ok=false, got ok=true", key)
				}
				if got != nil {
					t.Errorf("for key %q: expected nil, got %q", key, got)
				}
				continue
			}

			if !ok {
				t.Errorf("for key %q: expected ok=true, got ok=false", key)
				continue
			}
			if !bytes.Equal(got, want) {
				t.Errorf("for key %q: expected %q, got %q", key, want, got)
			}
		}
	}
}
