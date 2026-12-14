package hashring

import (
	"hash/crc32"
	"sort"
	"strconv"
	"sync"
)

// Ring maps arbitrary keys to nodes using consistent hashing with virtual nodes.
type Ring struct {
	mu       sync.RWMutex
	replicas int
	keys     []uint32
	nodes    map[uint32]string
	members  map[string]struct{}
}

func New(replicas int) *Ring {
	if replicas < 1 {
		replicas = 1
	}

	return &Ring{
		replicas: replicas,
		nodes:    make(map[uint32]string),
		members:  make(map[string]struct{}),
	}
}

func (r *Ring) AddNode(node string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.members[node]; exists {
		return
	}

	r.members[node] = struct{}{}
	r.rebuildLocked()
}

func (r *Ring) RemoveNode(node string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.members, node)
	r.rebuildLocked()
}

func (r *Ring) GetNode(key string) (string, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.keys) == 0 {
		return "", false
	}

	hash := checksum(key)
	idx := sort.Search(len(r.keys), func(i int) bool { return r.keys[i] >= hash })
	if idx == len(r.keys) {
		idx = 0
	}

	return r.nodes[r.keys[idx]], true
}

func (r *Ring) Nodes() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	nodes := make([]string, 0, len(r.members))
	for node := range r.members {
		nodes = append(nodes, node)
	}
	sort.Strings(nodes)
	return nodes
}

func (r *Ring) rebuildLocked() {
	r.keys = r.keys[:0]
	r.nodes = make(map[uint32]string, len(r.members)*r.replicas)

	for node := range r.members {
		for i := 0; i < r.replicas; i++ {
			hash := checksum(node + "#" + strconv.Itoa(i))
			r.keys = append(r.keys, hash)
			r.nodes[hash] = node
		}
	}

	sort.Slice(r.keys, func(i, j int) bool { return r.keys[i] < r.keys[j] })
}

func checksum(value string) uint32 {
	return crc32.ChecksumIEEE([]byte(value))
}
