package pokecache

type Cache struct {
	data map[string][]byte
}

func NewCache() *Cache {
	return &Cache{
		data: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	d := c.data
	d[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	d := c.data
	k, ok := d[key]
	if !ok {
		return nil, false
	}
	return k, true
}
