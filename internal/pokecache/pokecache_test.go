package pokecache

import (
	"bytes"
	"testing"
	"time"
)

const interval = 20 * time.Millisecond

func TestAddGet(t *testing.T) {
	cache := NewCache(interval)
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{key: "https://bigexample.com", val: []byte("testdata")},
		{key: "https://tobeclear.com", val: []byte("moredata")},
		{key: "https://threeintotal.com", val: []byte("evenmoredata")},
		{
			key: "",
			val: []byte("emptykey"),
		},
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
		actual, ok := cache.Get(c.key)
		if !ok {
			t.Errorf("Expected to find %v", c.val)
			continue
		}
		if !bytes.Equal(actual, c.val) {
			t.Errorf("for %v expected %s, got %s", c.key, c.val, actual)
		}
	}
}

func TestAddUpdate(t *testing.T) {
	cache := NewCache(interval)
	cache.Add("https://theone.com", []byte("first"))
	cache.Add("https://theone.com", []byte("second"))
	cache.Add("https://theone.com", []byte("third"))
	actual, ok := cache.Get("https://theone.com")
	if !ok {
		t.Errorf("Expected to find %v", []byte("third"))
		return
	}
	if !bytes.Equal(actual, []byte("third")) {
		t.Errorf("for %v expected %s, got %s", "https://theone.com", []byte("third"), actual)
	}
}

func TestGetNoKey(t *testing.T) {
	cache := NewCache(interval)
	cases := []struct {
			key string
		val []byte
	}{
		{
			key: "https://wrongkey.com",
			val: []byte("testdata"),
		},
	}

	for _, c := range cases {
		cache.Add(c.key, c.val)
		got, found := cache.Get("fakekey")
		if found {
			t.Errorf("Expected %v to not be found", "fakekey")
		}
		if got != nil {
			t.Errorf("Expected nil value, got %v", got)
		}
	}
}

func TestReapLoop(t *testing.T) {
	cache := NewCache(interval)
	cache.Add("https://thereaping.com", []byte("delete"))
	actual, ok := cache.Get("https://thereaping.com")
	if !ok {
		t.Errorf("Expected to find %v", []byte("delete"))
		return
	}
	if !bytes.Equal(actual, []byte("delete")) {
		t.Errorf("for %v expected %s, got %s", "https://thereaping.com", []byte("delete"), actual)
	}
	time.Sleep(5 * interval)
	_, ok = cache.Get("https://thereaping.com")
	if ok {
		t.Errorf("Didn't expect to find %v", []byte("delete"))
	}
}