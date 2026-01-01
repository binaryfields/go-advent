package cache

import (
	"sync"
)

// Cache interface defines the contract for all cache implementations
type Cache interface {
	Get(key string) (value any, found bool)
	Put(key string, value any)
	Delete(key string) bool
	Clear()
	Size() int
	Capacity() int
	HitRate() float64
}

// CachePolicy represents the eviction policy type
type CachePolicy int

const (
	LRU CachePolicy = iota
	LFU
	FIFO
)

type CacheMetrics struct {
	hits      int
	misses    int
	evictions int
}

type Node struct {
	key   string
	value any
	prev  *Node
	next  *Node
	freq  int
}

type NodeList struct {
	head *Node
	tail *Node
}

func NewNodeList() NodeList {
	return NodeList{head: nil, tail: nil}
}

func (l *NodeList) addToFront(node *Node) {
	if l.head == nil && l.tail == nil {
		l.head = node
		l.tail = node
	} else {
		prevHead := l.head
		prevHead.prev = node
		node.prev = nil
		node.next = prevHead
		l.head = node
	}
}

func (l *NodeList) addToBack(node *Node) {
	if l.head == nil && l.tail == nil {
		l.head = node
		l.tail = node
	} else {
		prevTail := l.tail
		prevTail.next = node
		node.prev = prevTail
		node.next = nil
		l.tail = node
	}
}

func (l *NodeList) removeFromList(node *Node) {
	if l.head == node && l.tail == node {
		l.head = nil
		l.tail = nil
	} else {
		switch node {
		case l.head:
			l.head = node.next
			l.head.prev = nil
		case l.tail:
			l.tail = node.prev
			l.tail.next = nil
		default:
			node.prev.next = node.next
			node.next.prev = node.prev
		}
	}
}

func (l *NodeList) Clear() {
	node := l.head
	for node != nil {
		tmp := node.next
		node.value = nil
		node.prev = nil
		node.next = nil
		node = tmp
	}
	l.head = nil
	l.tail = nil
}

func (l *NodeList) IsEmpty() bool {
	return l.head == nil && l.tail == nil
}

//
// LRU Cache Implementation
//

type LRUCache struct {
	// TODO: Add necessary fields for LRU implementation
	// Hint: Use a doubly-linked list + hash map
	capacity int
	cache    map[string]*Node
	nodes    NodeList
	metrics  CacheMetrics
}

// NewLRUCache creates a new LRU cache with the specified capacity
func NewLRUCache(capacity int) *LRUCache {
	if capacity == 0 {
		return nil
	}
	return &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*Node, capacity),
		nodes:    NewNodeList(),
		metrics: CacheMetrics{
			hits:      0,
			misses:    0,
			evictions: 0,
		},
	}
}

func (c *LRUCache) Get(key string) (any, bool) {
	node, found := c.cache[key]
	if !found {
		c.metrics.misses++
		return nil, false
	} else {
		c.metrics.hits++
	}

	if node != c.nodes.head {
		c.nodes.removeFromList(node)
		c.nodes.addToFront(node)
	}

	return node.value, true
}

func (c *LRUCache) Put(key string, value any) {
	if c.Size() == c.Capacity() {
		c.evict(c.nodes.tail)
		c.metrics.evictions++
	}

	node := &Node{
		key:   key,
		value: value,
		next:  nil,
		prev:  nil,
		freq:  0,
	}
	c.cache[key] = node
	c.nodes.addToFront(node)
}

func (c *LRUCache) Delete(key string) bool {
	node, found := c.cache[key]
	if !found {
		return false
	}
	c.evict(node)
	return true
}

func (c *LRUCache) Clear() {
	clear(c.cache)
	c.nodes.Clear()
}

func (c *LRUCache) Size() int {
	return len(c.cache)
}

func (c *LRUCache) Capacity() int {
	return c.capacity
}

func (c *LRUCache) HitRate() float64 {
	total := c.metrics.hits + c.metrics.misses
	if total == 0 {
		return 0
	}
	return float64(c.metrics.hits) / float64(total)
}

func (c *LRUCache) evict(node *Node) {
	delete(c.cache, node.key)
	c.nodes.removeFromList(node)
	node.prev = nil
	node.next = nil
	node.value = nil
}

// LFU Cache Implementation
type FreqGroup struct {
	freq int
	head *Node
	tail *Node
}

type LFUCache struct {
	capacity   int
	minFreq    int
	cache      map[string]*Node
	freqGroups map[int]*NodeList
	metrics    CacheMetrics
}

// NewLFUCache creates a new LFU cache with the specified capacity
func NewLFUCache(capacity int) *LFUCache {
	return &LFUCache{
		capacity:   capacity,
		minFreq:    0,
		cache:      make(map[string]*Node, capacity),
		freqGroups: make(map[int]*NodeList),
		metrics: CacheMetrics{
			hits:      0,
			misses:    0,
			evictions: 0,
		},
	}
}

func (c *LFUCache) Get(key string) (any, bool) {
	node, found := c.cache[key]
	if !found {
		c.metrics.misses++
		return nil, false
	} else {
		c.metrics.hits++
	}

	c.removeFromGroup(node)
	node.freq++
	c.addToGroup(node)

	return node.value, true
}

func (c *LFUCache) Put(key string, value any) {
	if c.Size() == c.Capacity() {
		group, found := c.freqGroups[c.minFreq]
		if found && !group.IsEmpty() {
			c.evict(group.tail)
		}
		c.metrics.evictions++
	}

	node := &Node{
		key:   key,
		value: value,
		next:  nil,
		prev:  nil,
		freq:  1,
	}
	c.cache[key] = node
	c.addToGroup(node)
}

func (c *LFUCache) Delete(key string) bool {
	node, found := c.cache[key]
	if !found {
		return false
	}
	c.evict(node)
	return true
}

func (c *LFUCache) Clear() {
	clear(c.cache)
	for _, group := range c.freqGroups {
		group.Clear()
	}
	clear(c.freqGroups)
	c.minFreq = 0
}

func (c *LFUCache) Size() int {
	return len(c.cache)
}

func (c *LFUCache) Capacity() int {
	return c.capacity
}

func (c *LFUCache) HitRate() float64 {
	total := c.metrics.hits + c.metrics.misses
	if total == 0 {
		return 0
	}
	return float64(c.metrics.hits) / float64(total)
}

func (c *LFUCache) evict(node *Node) {
	delete(c.cache, node.key)
	c.removeFromGroup(node)
	node.prev = nil
	node.next = nil
	node.value = nil
}

func (c *LFUCache) addToGroup(node *Node) {
	group, found := c.freqGroups[node.freq]
	if found {
		group.addToFront(node)
	} else {
		newGroup := NewNodeList()
		newGroup.addToFront(node)
		c.freqGroups[node.freq] = &newGroup
	}
	if c.minFreq == 0 || c.minFreq > node.freq {
		c.minFreq = node.freq
	}
}

func (c *LFUCache) removeFromGroup(node *Node) {
	group, found := c.freqGroups[node.freq]
	if found {
		group.removeFromList(node)
		if group.IsEmpty() {
			delete(c.freqGroups, node.freq)
			if c.minFreq == node.freq {
				c.invalidateMinFreq()
			}
		}
	}
}

func (c *LFUCache) invalidateMinFreq() {

	if len(c.freqGroups) > 0 {
		_, found := c.freqGroups[c.minFreq+1]
		if found {
			c.minFreq = c.minFreq + 1
			return
		}
		c.minFreq = 0
		for key, _ := range c.freqGroups {
			if c.minFreq == 0 {
				c.minFreq = key
			} else {
				c.minFreq = min(c.minFreq, key)
			}
		}
	} else {
		c.minFreq = 0
	}
}

//
// FIFO Cache Implementation
//

type FIFOCache struct {
	capacity int
	cache    map[string]*Node
	nodes    NodeList
	metrics  CacheMetrics
}

// NewFIFOCache creates a new FIFO cache with the specified capacity
func NewFIFOCache(capacity int) *FIFOCache {
	return &FIFOCache{
		capacity: capacity,
		cache:    make(map[string]*Node, capacity),
		nodes:    NewNodeList(),
		metrics: CacheMetrics{
			hits:      0,
			misses:    0,
			evictions: 0,
		},
	}
}

func (c *FIFOCache) Get(key string) (any, bool) {
	node, found := c.cache[key]
	if !found {
		c.metrics.misses++
		return nil, false
	} else {
		c.metrics.hits++
	}

	return node.value, true
}

func (c *FIFOCache) Put(key string, value any) {
	if c.Size() == c.Capacity() {
		c.evict(c.nodes.head)
		c.metrics.evictions++
	}

	node := &Node{
		key:   key,
		value: value,
		next:  nil,
		prev:  nil,
		freq:  0,
	}
	c.cache[key] = node
	c.nodes.addToBack(node)
}

func (c *FIFOCache) Delete(key string) bool {
	node, found := c.cache[key]
	if !found {
		return false
	}
	c.evict(node)
	return true
}

func (c *FIFOCache) Clear() {
	clear(c.cache)
	c.nodes.Clear()
}

func (c *FIFOCache) Size() int {
	return len(c.cache)
}

func (c *FIFOCache) Capacity() int {
	return c.capacity
}

func (c *FIFOCache) HitRate() float64 {
	total := c.metrics.hits + c.metrics.misses
	if total == 0 {
		return 0
	}
	return float64(c.metrics.hits) / float64(total)
}

func (c *FIFOCache) evict(node *Node) {
	delete(c.cache, node.key)
	c.nodes.removeFromList(node)
	node.prev = nil
	node.next = nil
	node.value = nil
}

//
// Thread-Safe Cache Wrapper
//

type ThreadSafeCache struct {
	cache Cache
	mu    sync.RWMutex
}

// NewThreadSafeCache wraps any cache implementation to make it thread-safe
func NewThreadSafeCache(cache Cache) *ThreadSafeCache {
	return &ThreadSafeCache{
		cache: cache,
		mu:    sync.RWMutex{},
	}
}

func (c *ThreadSafeCache) Get(key string) (any, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cache.Get(key)
}

func (c *ThreadSafeCache) Put(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache.Put(key, value)
}

func (c *ThreadSafeCache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cache.Delete(key)
}

func (c *ThreadSafeCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache.Clear()
}

func (c *ThreadSafeCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cache.Size()
}

func (c *ThreadSafeCache) Capacity() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cache.Capacity()
}

func (c *ThreadSafeCache) HitRate() float64 {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.cache.HitRate()
}

//
// Cache Factory Functions
//

// NewCache creates a cache with the specified policy and capacity
func NewCache(policy CachePolicy, capacity int) Cache {
	switch policy {
	case LRU:
		return NewLRUCache(capacity)
	case LFU:
		return NewLFUCache(capacity)
	case FIFO:
		return NewFIFOCache(capacity)
	default:
		return NewLRUCache(capacity)
	}
}

// NewThreadSafeCacheWithPolicy creates a thread-safe cache with the specified policy
func NewThreadSafeCacheWithPolicy(policy CachePolicy, capacity int) Cache {
	return NewThreadSafeCache(NewCache(policy, capacity))
}
