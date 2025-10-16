package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type TunnelType string

const (
	LocalForward  TunnelType = "local"
	RemoteForward TunnelType = "remote"
	DynamicForward TunnelType = "dynamic"
)

type TunnelConfig struct {
	Name            string     `json:"name"`
	Type            TunnelType `json:"type"`
	LocalAddr       string     `json:"local_addr"`   // For local and remote forwarding
	RemoteAddr      string     `json:"remote_addr"`  // For local and remote forwarding
	DynamicAddr     string     `json:"dynamic_addr"` // For dynamic forwarding
	ServerAddr      string     `json:"server_addr"`
	Username        string     `json:"username"`
	Password        string     `json:"password,omitempty"`
	PrivateKey      string     `json:"private_key,omitempty"`
	KeepAlive       bool       `json:"keep_alive"`
	Reconnect       bool       `json:"reconnect"`
	ReconnectInterval int      `json:"reconnect_interval"` // in seconds
	Enable          bool       `json:"enable"`             // Whether to start this tunnel on program startup
}

// UnmarshalJSON implements custom unmarshalling for TunnelConfig to set Enable=true by default
func (tc *TunnelConfig) UnmarshalJSON(data []byte) error {
	// Create a temporary struct with the same fields but enable as a pointer
	// to detect if the field was provided in the JSON
	type TempTunnelConfig struct {
		Name            string      `json:"name"`
		Type            TunnelType  `json:"type"`
		LocalAddr       string      `json:"local_addr"`
		RemoteAddr      string      `json:"remote_addr"`
		DynamicAddr     string      `json:"dynamic_addr"`
		ServerAddr      string      `json:"server_addr"`
		Username        string      `json:"username"`
		Password        string      `json:"password,omitempty"`
		PrivateKey      string      `json:"private_key,omitempty"`
		KeepAlive       bool        `json:"keep_alive"`
		Reconnect       bool        `json:"reconnect"`
		ReconnectInterval int       `json:"reconnect_interval"`
		Enable          *bool       `json:"enable"` // Use pointer to detect if field is present
	}

	var temp TempTunnelConfig
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	// Copy values
	tc.Name = temp.Name
	tc.Type = temp.Type
	tc.LocalAddr = temp.LocalAddr
	tc.RemoteAddr = temp.RemoteAddr
	tc.DynamicAddr = temp.DynamicAddr
	tc.ServerAddr = temp.ServerAddr
	tc.Username = temp.Username
	tc.Password = temp.Password
	tc.PrivateKey = temp.PrivateKey
	tc.KeepAlive = temp.KeepAlive
	tc.Reconnect = temp.Reconnect
	tc.ReconnectInterval = temp.ReconnectInterval

	// Set Enable to true if not provided, otherwise use the provided value
	if temp.Enable == nil {
		tc.Enable = true // Default to true if not specified
	} else {
		tc.Enable = *temp.Enable
	}

	return nil
}

type Config struct {
	Tunnels []TunnelConfig `json:"tunnels"`
}

func LoadConfigFromFile(filePath string) (*Config, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	return &config, nil
}

func (c *Config) Validate() error {
	for i, tunnel := range c.Tunnels {
		if tunnel.Name == "" {
			return fmt.Errorf("tunnel %d: name is required", i)
		}
		
		switch tunnel.Type {
		case LocalForward:
			if tunnel.LocalAddr == "" || tunnel.RemoteAddr == "" {
				return fmt.Errorf("tunnel %s: local_addr and remote_addr are required for local forwarding", tunnel.Name)
			}
		case RemoteForward:
			if tunnel.LocalAddr == "" || tunnel.RemoteAddr == "" {
				return fmt.Errorf("tunnel %s: local_addr and remote_addr are required for remote forwarding", tunnel.Name)
			}
		case DynamicForward:
			if tunnel.DynamicAddr == "" {
				return fmt.Errorf("tunnel %s: dynamic_addr is required for dynamic forwarding", tunnel.Name)
			}
		default:
			return fmt.Errorf("tunnel %s: invalid tunnel type %s", tunnel.Name, tunnel.Type)
		}

		if tunnel.ServerAddr == "" || tunnel.Username == "" {
			return fmt.Errorf("tunnel %s: server_addr and username are required", tunnel.Name)
		}
	}

	return nil
}