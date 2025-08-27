package pokecache

import (
	"time"
	"sync"
	"errors"
)

type Cache struct {
	Mu sync.Mutex
	Entries map[string]Entry
	Interval time.Duration
}
	
type Entry struct {
	CreatedAt time.Time
	Val []byte
}

//const interval := "10m"


func ReapLoop(cache *Cache){
	for {
		time.Sleep(20 * time.Second)
		for k, v := range cache.Entries{
			if time.Since(v.CreatedAt) > cache.Interval{
				cache.clearCache(k)
			}
		}
	}
}

func (c *Cache) clearCache(index string) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	delete(c.Entries, index)
}

func (c *Cache) Add(url string, val []byte) error {
	//Check if it exists:
	c.Mu.Lock()
	defer c.Mu.Unlock()
	if c.Entries == nil{
		c.Entries = make(map[string]Entry)
	}
	_, exists := c.Entries[url]
	if exists {
		return errors.New("Key already exists")
	}
	c.Entries[url] = Entry{
			CreatedAt: time.Now(),
			Val: val,
			}
	return nil
}

func (c *Cache) Get(url string) ([]byte, error) {
	c.Mu.Lock()
	defer c.Mu.Unlock()
	entry, exists := c.Entries[url]
	if !exists {
		return nil, errors.New("Key not found")
	}
	return entry.Val, nil
}
	
