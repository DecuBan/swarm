// Copyright 2025 DecuBan
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package runtime contains the ModuleManager responsible for constructing,
// tracking, starting, and stopping modules. It supports:
//
//   - registering module factories
//   - building modules lazily
//   - starting lifecycle-aware modules
//   - stopping modules in reverse order
//   - thread-safe module access
package runtime

import (
	"context"
	"fmt"
	"maps"
	"sync"
)

// ModuleManager manages module factories and constructed module instances.
// It ensures consistent and thread-safe lifecycle handling.
type ModuleManager struct {
	mu        sync.RWMutex
	factories map[string]ModuleFactoryFunc
	modules   map[string]Module
	started   bool
}

// NewModuleManager creates an empty module manager.
func NewModuleManager() *ModuleManager {
	return &ModuleManager{
		factories: make(map[string]ModuleFactoryFunc),
		modules:   make(map[string]Module),
	}
}

// RegisterFactory registers a new module factory under a given name.
// This does NOT construct the module immediately.
// Panics on duplicate names or invalid input.
func (mm *ModuleManager) RegisterFactory(name string, factory ModuleFactoryFunc) {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if name == "" || factory == nil {
		panic("invalid factory")
	}

	if _, exists := mm.factories[name]; exists {
		panic(fmt.Sprintf("factory already registered: %s", name))
	}

	mm.factories[name] = factory
}

// Build constructs all missing modules from registered factories.
// It does NOT start them.
func (mm *ModuleManager) Build() error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	for name, factory := range mm.factories {
		// Skip already-built modules
		if _, exists := mm.modules[name]; exists {
			continue
		}

		mod, err := factory()
		if err != nil {
			return fmt.Errorf("create module %s: %w", name, err)
		}
		if mod == nil {
			return fmt.Errorf("factory %s returned nil", name)
		}

		mm.modules[name] = mod
	}

	return nil
}

// Start runs startup for all lifecycle-enabled modules.
// Modules are copied into a snapshot to avoid holding locks during initialization.
func (mm *ModuleManager) Start(ctx context.Context) error {
	mm.mu.RLock()
	if mm.started {
		mm.mu.RUnlock()
		return nil
	}

	// Snapshot module map
	modulesCopy := make(map[string]Module, len(mm.modules))
	maps.Copy(modulesCopy, mm.modules)

	mm.mu.RUnlock()

	for name, module := range modulesCopy {
		if lc, ok := module.(Lifecycle); ok {
			if err := lc.Start(ctx); err != nil {
				return fmt.Errorf("start module %s: %w", name, err)
			}
		}
	}

	mm.mu.Lock()
	mm.started = true
	mm.mu.Unlock()

	return nil
}

// Stop gracefully stops all lifecycle-enabled modules in reverse order.
func (mm *ModuleManager) Stop(ctx context.Context) error {
	mm.mu.RLock()

	// Extract module names in order
	names := make([]string, 0, len(mm.modules))
	for name := range mm.modules {
		names = append(names, name)
	}

	// Resolve names to instances
	mods := make([]Module, 0, len(names))
	for _, name := range names {
		mods = append(mods, mm.modules[name])
	}
	mm.mu.RUnlock()

	// Stop in reverse (LIFO)
	var combinedErr error
	for i := len(mods) - 1; i >= 0; i-- {
		if lc, ok := mods[i].(Lifecycle); ok {
			if err := lc.Stop(ctx); err != nil {
				if combinedErr == nil {
					combinedErr = fmt.Errorf("stop error: %w", err)
				} else {
					combinedErr = fmt.Errorf("%v; %w", combinedErr, err)
				}
			}
		}
	}

	return combinedErr
}

// Get returns an already-built module instance by name.
// Returns false if the module does not exist.
func (mm *ModuleManager) Get(name string) (Module, bool) {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	mod, ok := mm.modules[name]

	return mod, ok
}
