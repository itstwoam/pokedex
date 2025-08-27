package utils

import (
	"io"
	"encoding/json"
	"fmt"
	"net/http"
	"bytes"
	"github.com/itstwoam/pokedex/pkg/pokecache"
)

func GetJSON[T any](url string, cache *pokecache.Cache) (*T, error) {
	if cache.Entries == nil{
		cache.Entries = make(map[string]pokecache.Entry)
	}
	_, exists := cache.Entries[url]
	if !exists{
		fmt.Println("Requesting data from website")
		resp, err := http.Get(url)
		if err != nil{
			return nil, fmt.Errorf("Get request failed %w", err)
		}
		defer resp.Body.Close()
	
		if resp.StatusCode != http.StatusOK{
			return nil, fmt.Errorf("unexptected status code: %v", resp.StatusCode)
		}

		bodyBytes,err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, fmt.Errorf("failed to read response body: %w", err)
		}
		//Should add this to the cache
		if err := cache.Add(url, bodyBytes); err != nil {
			fmt.Println("failed to add url to cache")
		}
	}	
	var result T
	jsonData, err := cache.Get(url)
	if err != nil{
		return nil, fmt.Errorf("Failed to retrieve cached data %w", err)
	}
	if !json.Valid(jsonData){
		return nil, fmt.Errorf("response is not valid JSON")
	}
	if err := json.NewDecoder(bytes.NewReader(jsonData)).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode failed: %w", err)
	}
	return &result, nil
}
