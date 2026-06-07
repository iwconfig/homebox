package config

import "time"

type WebhookConf struct {
	Timeout            time.Duration `yaml:"timeout" conf:"default:10s"`
	MaxRetries         int           `yaml:"max_retries" conf:"default:3"`
	BlockLocalhost     bool          `yaml:"block_localhost" conf:"default:true"`
	BlockLocalNets     bool          `yaml:"block_local_nets" conf:"default:true"`
	BlockBogonNets     bool          `yaml:"block_bogon_nets" conf:"default:true"`
	BlockCloudMetadata bool          `yaml:"block_cloud_metadata" conf:"default:true"`
}
