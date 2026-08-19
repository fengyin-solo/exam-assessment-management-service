package report

type Cache struct{ items map[string][]string }

func NewCache() *Cache                           { return &Cache{items: make(map[string][]string)} }
func (c *Cache) Put(key string, values []string) { c.items[key] = values }
func (c *Cache) Get(key string) []string         { return c.items[key] }
