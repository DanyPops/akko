// base.go — BaseAdapter embeds common fields shared by all adapters.
package adapters

import "time"

// BaseAdapter provides default implementations for Cost, Priority, CacheTTL.
// Embed in concrete adapters to avoid boilerplate.
type BaseAdapter struct {
	name     string
	cost     AdapterCost
	priority int
	cacheTTL time.Duration
}

func NewBase(name string, cost AdapterCost, priority int, ttl time.Duration) BaseAdapter {
	return BaseAdapter{name: name, cost: cost, priority: priority, cacheTTL: ttl}
}

func (b BaseAdapter) Name() string      { return b.name }
func (b BaseAdapter) Cost() AdapterCost { return b.cost }
func (b BaseAdapter) Priority() int     { return b.priority }
func (b BaseAdapter) CacheTTL() time.Duration { return b.cacheTTL }
