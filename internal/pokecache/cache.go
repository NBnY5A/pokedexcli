package pokecache

type Cache struct {
	content map[string][]byte
}

func NewCache() *Cache {
	return &Cache{content: make(map[string][]byte)}
}

func (c *Cache) AddKey(key string, val []byte) {
	c.content[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	content, ok := c.content[key]
	if !ok {
		return nil, false
	}

	return content, ok
}
