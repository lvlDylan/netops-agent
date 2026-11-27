package collector

import (
	"fmt"
	"time"
)

type Collector struct {
	deviceID string
	identity Identity
}

func NewCollector(deviceID string, agentVersion string) (*Collector, error) {
	id, err := collectIdentity(agentVersion)
	if err != nil {
		return nil, fmt.Errorf("échec collecte identité: %w", err)
	}

	return &Collector{
		deviceID: deviceID,
		identity: id,
	}, nil
}

func (c *Collector) Identity() Identity {
	return c.identity
}

func (c *Collector) Collect() (*Payload, error) {
	uptime, err := collectUptime()
	if err != nil {
		return nil, fmt.Errorf("échec collecte uptime: %w", err)
	}

	cpuMetrics, err := collectCPU()
	if err != nil {
		return nil, fmt.Errorf("échec collecte cpu: %w", err)
	}

	memMetrics, err := collectMemory()
	if err != nil {
		return nil, fmt.Errorf("échec collecte mem: %w", err)
	}

	diskMetrics, err := collectDisk()
	if err != nil {
		return nil, fmt.Errorf("échec collecte disque: %w", err)
	}

	return &Payload{
		DeviceID: c.deviceID,
		SendAt:   time.Now().UTC(),
		Metrics: Metrics{
			UptimeSeconds: uptime,
			CPU:           cpuMetrics,
			Memory:        memMetrics,
			Disk:          diskMetrics,
		},
	}, nil
}
