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

// Package runtime defines core module interfaces used by the Swarm framework.
// A module is a reusable, composable component that can be built and optionally
// started/stopped during the application lifecycle.
package runtime

import "context"

// Module is the base interface for all modules.
// Every module must have a stable, unique name.
type Module interface {
	Name() string
}

// Lifecycle extends Module with Startup and Shutdown logic.
// Modules implementing this interface will participate in the app lifecycle.
type Lifecycle interface {
	Module
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}

// ModuleFactoryFunc describes a factory function used to construct modules.
// This is used by SwarmApp and ModuleManager to lazily create modules.
type ModuleFactoryFunc func() (Module, error)
