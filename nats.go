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
	"fmt"

	"github.com/nats-io/nats.go"
	"github.com/taouniverse/tao"
)

// M config of nats
var M = &Config{}

// Factory manages all instances
var Factory *tao.BaseFactory[*nats.Conn]

func init() {
	var err error
	Factory, err = tao.Register(ConfigKey, M, NewNats)
	if err != nil {
		panic(err.Error())
	}
}

// NewNats constructor for factory pattern
func NewNats(name string, cfg InstanceConfig) (*nats.Conn, func() error, error) {
	opts := []nats.Option{
		nats.Name(cfg.Name),
		nats.Timeout(cfg.Timeout),
	}

	if cfg.Reconnect {
		opts = append(opts,
			nats.ReconnectWait(cfg.ReconnectWait),
			nats.MaxReconnects(cfg.MaxReconnect),
		)
	}
	if cfg.User != "" && cfg.Password != "" {
		opts = append(opts, nats.UserInfo(cfg.User, cfg.Password))
	} else if cfg.Token != "" {
		opts = append(opts, nats.Token(cfg.Token))
	}

	conn, err := nats.Connect(cfg.URL, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("nats: connect %q failed: %w", cfg.URL, err)
	}

	closer := func() error {
		conn.Close()
		return nil
	}

	return conn, closer, nil
}

// Nats returns the default instance
func Nats() (*nats.Conn, error) {
	return Factory.Get(M.GetDefaultInstanceName())
}

// GetNats returns the instance by name
func GetNats(name string) (*nats.Conn, error) {
	return Factory.Get(name)
}
