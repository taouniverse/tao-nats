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
	"os"
	"testing"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/stretchr/testify/assert"
	"github.com/taouniverse/tao"
)

// TestConfig_ValidSelf 测试配置默认值填充
func TestConfig_ValidSelf(t *testing.T) {
	n := &Config{
		BaseMultiConfig: tao.BaseMultiConfig[InstanceConfig]{
			Instances: []tao.Instance[InstanceConfig]{
				{Name: "default", Cfg: InstanceConfig{}},
			},
		},
		RunAfters: []string{},
	}
	n.ValidSelf()

	inst, _ := n.GetInstanceByName("default")
	assert.Equal(t, "nats://localhost:4222", inst.URL)
	assert.True(t, inst.Reconnect)
	assert.Equal(t, 5, inst.MaxReconnect)
}

// TestConfig_MultiInstance 测试多实例配置
func TestConfig_MultiInstance(t *testing.T) {
	cfg := &Config{
		BaseMultiConfig: tao.BaseMultiConfig[InstanceConfig]{
			Instances: []tao.Instance[InstanceConfig]{
				{
					Name: "primary",
					Cfg: InstanceConfig{
						URL:      "nats://primary:4222",
						User:     "admin",
						Password: "secret",
					},
				},
				{Name: "secondary", Cfg: InstanceConfig{}},
			},
		},
	}
	cfg.ValidSelf()

	primary, _ := cfg.GetInstanceByName("primary")
	assert.Equal(t, "nats://primary:4222", primary.URL)
	secondary, _ := cfg.GetInstanceByName("secondary")
	assert.Equal(t, "nats://localhost:4222", secondary.URL)
	assert.True(t, secondary.Reconnect)
}

// TestIntegration 集成测试
// 通过环境变量 TAO_TEST_MULTI_INSTANCE 指定配置文件：
//   - 不设置或设置为空/"false"：使用默认单实例配置 (test.yaml)
//   - 设置为 "true"：使用多实例配置 (test_multi.yaml)
//
// 示例：
//
//	# 运行所有测试（单实例模式，默认）
//	go test -v ./...
//
//	# 运行所有测试（多实例模式）
//	TAO_TEST_MULTI_INSTANCE=true go test -v ./...
func TestIntegration(t *testing.T) {
	isMulti := os.Getenv("TAO_TEST_MULTI_INSTANCE") == "true"

	configPath := "./test.yaml"
	if isMulti {
		configPath = "./test_multi.yaml"
		t.Log("使用多实例配置进行测试")
	} else {
		t.Log("使用单实例配置进行测试")
	}

	err := tao.SetConfigPath(configPath)
	assert.Nil(t, err)

	// 测试获取默认实例
	conn, err := Nats()
	assert.Nil(t, err)
	assert.NotNil(t, conn)
	t.Log("默认实例连接成功")

	// 测试连接状态
	status := conn.Status()
	assert.Equal(t, nats.CONNECTED, status)
	t.Logf("连接状态: %v", status)

	// 测试发布消息
	testSubject := "test.integration"
	testData := []byte("hello from tao-nats")
	err = conn.Publish(testSubject, testData)
	assert.Nil(t, err)
	t.Log("消息发布成功")

	// 测试订阅消息
	received := make(chan []byte, 1)
	sub, err := conn.Subscribe(testSubject, func(msg *nats.Msg) {
		received <- msg.Data
	})
	assert.Nil(t, err)
	defer func() { _ = sub.Unsubscribe() }()
	t.Log("订阅成功")

	// 再次发布，验证订阅能收到
	err = conn.Publish(testSubject, testData)
	assert.Nil(t, err)

	select {
	case data := <-received:
		assert.Equal(t, testData, data)
		t.Log("消息接收成功")
	case <-time.After(2 * time.Second):
		t.Fatal("等待消息超时")
	}

	// 如果是多实例配置，测试获取指定实例
	if !isMulti {
		return
	}

	// 获取指定实例 primary
	primaryConn, err := GetNats("primary")
	assert.Nil(t, err)
	assert.NotNil(t, primaryConn)
	assert.Equal(t, conn, primaryConn, "Nats() 应该返回默认实例 primary")
	t.Log("primary 实例获取成功")

	// 获取指定实例 secondary
	secondaryConn, err := GetNats("secondary")
	assert.Nil(t, err)
	assert.NotNil(t, secondaryConn)
	t.Log("secondary 实例获取成功")

	// 验证 primary 和 secondary 是不同的连接
	assert.NotEqual(t, primaryConn, secondaryConn, "primary 和 secondary 应该是不同的连接")
	t.Log("primary 和 secondary 是不同的连接")

	// 测试 secondary 也能正常工作
	err = secondaryConn.Publish(testSubject, []byte("from secondary"))
	assert.Nil(t, err)
	t.Log("secondary 实例发布成功")
}
