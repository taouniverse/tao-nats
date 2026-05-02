// Copyright 2026 huija
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package nats

import (
	"context"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/taouniverse/tao"
)

// ConfigKey for this repo
const ConfigKey = "nats"

// InstanceConfig 单实例配置
type InstanceConfig struct {
	URL           string        `json:"url" yaml:"url"`
	User          string        `json:"user,omitempty" yaml:"user,omitempty"`
	Password      string        `json:"password,omitempty" yaml:"password,omitempty"`
	Token         string        `json:"token,omitempty" yaml:"token,omitempty"`
	Name          string        `json:"name,omitempty" yaml:"name,omitempty"`
	Reconnect     bool          `json:"reconnect" yaml:"reconnect"`
	MaxReconnect  int           `json:"max_reconnect" yaml:"max_reconnect"`
	ReconnectWait time.Duration `json:"reconnect_wait" yaml:"reconnect_wait"`
	Timeout       time.Duration `json:"timeout" yaml:"timeout"`
}

var defaultNatsInstance = InstanceConfig{
	URL:           "nats://localhost:4222",
	Reconnect:     true,
	MaxReconnect:  5,
	ReconnectWait: 2 * time.Second,
	Timeout:       10 * time.Second,
}

// Config is the total configuration, implements tao.MultiConfig interface
type Config struct {
	tao.BaseMultiConfig[InstanceConfig]
	RunAfters []string `json:"run_after,omitempty"`
}

var defaultNats = &Config{
	RunAfters: []string{},
}

// Name returns the config key name
func (n *Config) Name() string {
	return ConfigKey
}

// ValidSelf validates and sets default values for the config
func (n *Config) ValidSelf() {
	if n.RunAfters == nil {
		n.RunAfters = defaultNats.RunAfters
	}
	for i := range n.Instances {
		inst := &n.Instances[i].Cfg
		if inst.URL == "" {
			inst.URL = defaultNatsInstance.URL
		}
		if !inst.Reconnect {
			inst.Reconnect = defaultNatsInstance.Reconnect
		}
		if inst.Timeout == 0 {
			inst.Timeout = defaultNatsInstance.Timeout
		}
		if inst.MaxReconnect == 0 {
			inst.MaxReconnect = defaultNatsInstance.MaxReconnect
		}
		if inst.ReconnectWait == 0 {
			inst.ReconnectWait = defaultNatsInstance.ReconnectWait
		}
	}
}

// ToTask converts the config to a tao.Task
func (n *Config) ToTask() tao.Task {
	return tao.NewTask(
		ConfigKey,
		func(ctx context.Context, param tao.Parameter) (tao.Parameter, error) {
			select {
			case <-ctx.Done():
				return param, tao.NewError(tao.ContextCanceled, "%s: context has been canceled", ConfigKey)
			default:
			}
			for _, inst := range n.Instances {
				name := inst.Name
				conn, err := Factory.Get(name)
				if err != nil {
					return param, err
				}
				if conn.Status() != nats.CONNECTED {
					return param, tao.NewError(tao.TaskRunError, "%s: instance %q is not connected", ConfigKey, name)
				}
			}
			return param, nil
		})
}

// RunAfter returns the list of tasks to run after
func (n *Config) RunAfter() []string {
	return n.RunAfters
}
