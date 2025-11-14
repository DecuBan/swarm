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

// Package runtime provides the core application lifecycle management
// for the Swarm framework. It handles module registration, building,
// startup, graceful shutdown, and signal handling.
package runtime

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// SwarmApp represents the main application instance.
// It coordinates module registration, initialization,
// lifecycle management, and graceful shutdown.
type SwarmApp struct {
	modules *ModuleManager
}

// NewSwarmApp creates a new application with an empty module manager.
func NewSwarmApp() *SwarmApp {
	return &SwarmApp{
		modules: NewModuleManager(),
	}
}

// RegisterModule registers a module factory under a given name.
// Modules will be constructed during Build() or Start().
func (a *SwarmApp) RegisterModule(name string, factory ModuleFactoryFunc) {
	a.modules.RegisterFactory(name, factory)
}

// Build constructs all modules registered via factories.
// It does not start them.
func (a *SwarmApp) Build() error {
	return a.modules.Build()
}

// Start builds all modules (if not built yet), starts them,
// and blocks until the application is stopped either by:
//   - context cancellation
//   - termination signal (SIGINT, SIGTERM)
func (a *SwarmApp) Start(ctx context.Context) error {
	if err := a.modules.Build(); err != nil {
		return fmt.Errorf("build modules: %w", err)
	}
	if err := a.modules.Start(ctx); err != nil {
		return fmt.Errorf("start modules: %w", err)
	}

	// Wait for signal or context cancel
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-ctx.Done():
		return a.Stop(context.Background())
	case s := <-sig:
		_ = a.Stop(context.Background())
		return fmt.Errorf("terminated by signal: %v", s)
	}
}

// Run starts the app with a background context.
// Blocks until stopped.
func (a *SwarmApp) Run() error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	return a.Start(ctx)
}

// Stop gracefully stops all lifecycle-enabled modules.
// A timeout protects against modules hanging during shutdown.
func (a *SwarmApp) Stop(ctx context.Context) error {
	tctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	return a.modules.Stop(tctx)
}

// GetModule returns a module instance by name.
// Second return value indicates whether the module exists.
func (a *SwarmApp) GetModule(name string) (Module, bool) {
	return a.modules.Get(name)
}
