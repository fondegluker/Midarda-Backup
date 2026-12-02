package destination

import (
"context"
"fmt"
"sync"

"midarda-backup/internal/app"
)

// DestinationManager manages destinations
type DestinationManager struct {
destinations map[string]app.Destination
mu           sync.RWMutex
}

// NewDestinationManager creates a new destination manager
func NewDestinationManager() *DestinationManager {
return &DestinationManager{
destinations: make(map[string]app.Destination),
}
}

// AddDestination adds a destination
func (m *DestinationManager) AddDestination(name string, dest app.Destination) error {
m.mu.Lock()
defer m.mu.Unlock()

if _, exists := m.destinations[name]; exists {
return fmt.Errorf("destination %q already exists", name)
}

m.destinations[name] = dest
fmt.Printf("Added destination: %s\n", name)
return nil
}

// GetDestination returns a destination by name
func (m *DestinationManager) GetDestination(name string) (app.Destination, bool) {
m.mu.RLock()
defer m.mu.RUnlock()

dest, exists := m.destinations[name]
return dest, exists
}

// ListDestinations returns list of all destination names
func (m *DestinationManager) ListDestinations() []string {
m.mu.RLock()
defer m.mu.RUnlock()

names := make([]string, 0, len(m.destinations))
for name := range m.destinations {
names = append(names, name)
}

return names
}

// RemoveDestination removes a destination
func (m *DestinationManager) RemoveDestination(name string) {
m.mu.Lock()
defer m.mu.Unlock()

delete(m.destinations, name)
fmt.Printf("Removed destination: %s\n", name)
}

// Close closes all destinations
func (m *DestinationManager) Close() {
m.mu.Lock()
defer m.mu.Unlock()

for name := range m.destinations {
delete(m.destinations, name)
fmt.Printf("Closed destination: %s\n", name)
}
}

// HealthStatus returns health status of all destinations
func (m *DestinationManager) HealthStatus() map[string]string {
m.mu.RLock()
defer m.mu.RUnlock()

status := make(map[string]string)
for name := range m.destinations {
status[name] = "healthy" // Placeholder
}

return status
}

// PutToAll sends to all destinations
func (m *DestinationManager) PutToAll(ctx context.Context, object app.Object) map[string]error {
m.mu.RLock()
defer m.mu.RUnlock()

results := make(map[string]error)

for name, dest := range m.destinations {
fmt.Printf("Uploading to destination: %s\n", name)

_, err := dest.Put(ctx, object, app.Progress{})
results[name] = err

if err != nil {
fmt.Printf("  ✗ Failed: %v\n", err)
} else {
fmt.Printf("  ✓ Success\n")
}
}

return results
}
