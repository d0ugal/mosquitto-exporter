package main

import (
	"testing"

	dto "github.com/prometheus/client_model/go"
)

type sysMessage struct{ topic, payload string }

func (m sysMessage) Duplicate() bool   { return false }
func (m sysMessage) Qos() byte         { return 0 }
func (m sysMessage) Retained() bool    { return false }
func (m sysMessage) Topic() string     { return m.topic }
func (m sysMessage) MessageID() uint16 { return 0 }
func (m sysMessage) Payload() []byte   { return []byte(m.payload) }
func (m sysMessage) Ack()              {}

// The client counts go up and down, so they must not be counters.
func TestClientCountsAreGauges(t *testing.T) {
	mc := &MosquittoCollector{metrics: NewMosquittoMetrics()}

	mc.messageHandler(nil, sysMessage{"$SYS/broker/clients/total", "5"})
	mc.messageHandler(nil, sysMessage{"$SYS/broker/clients/maximum", "7"})

	families, err := mc.metrics.GetRegistry().GetRegistry().Gather()
	if err != nil {
		t.Fatal(err)
	}

	types := map[string]dto.MetricType{}
	for _, f := range families {
		types[f.GetName()] = f.GetType()
	}

	for _, name := range []string{"broker_clients_total", "broker_clients_maximum"} {
		if got, ok := types[name]; !ok || got != dto.MetricType_GAUGE {
			t.Errorf("%s: present=%v type=%v, want a gauge", name, ok, got)
		}
	}
}
