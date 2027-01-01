package main

import (
	"sync"
	"testing"
)

func publish(mc *MosquittoCollector, topic, payload string) {
	mc.messageHandler(nil, sysMessage{topic, payload})
}

func gathered(t *testing.T, mc *MosquittoCollector) map[string]float64 {
	t.Helper()

	families, err := mc.metrics.GetRegistry().GetRegistry().Gather()
	if err != nil {
		t.Fatal(err)
	}

	values := map[string]float64{}

	for _, f := range families {
		m := f.GetMetric()[0]
		values[f.GetName()] = m.GetGauge().GetValue() + m.GetCounter().GetValue()
	}

	return values
}

func TestBrokerPayloads(t *testing.T) {
	mc := &MosquittoCollector{metrics: NewMosquittoMetrics(), config: &MosquittoExporterConfig{}}

	publish(mc, "$SYS/broker/log/M/subscribe", "client subscribed")
	publish(mc, "$SYS/broker/offset", "-5")
	publish(mc, "$SYS/broker/uptime", "12 seconds")
	publish(mc, "$SYS/broker/messages/stored", "3")

	got := gathered(t, mc)

	if v, ok := got["broker_log_M_subscribe"]; ok {
		t.Errorf("a payload that is not a number was published as %v", v)
	}

	if got["broker_offset"] != -5 {
		t.Errorf("broker_offset = %v, want -5", got["broker_offset"])
	}

	if got["broker_uptime_seconds_total"] != 12 {
		t.Errorf("broker_uptime_seconds_total = %v, want 12", got["broker_uptime_seconds_total"])
	}

	if _, ok := got["broker_messages_stored"]; ok {
		t.Error("the deprecated duplicate broker_messages_stored is published")
	}
}

func TestBrokerValuesAreDroppedWhileDisconnected(t *testing.T) {
	mc := &MosquittoCollector{metrics: NewMosquittoMetrics(), config: &MosquittoExporterConfig{}}

	send := func() {
		publish(mc, "$SYS/broker/clients/connected", "14")
		publish(mc, "$SYS/broker/bytes/sent", "100")
	}

	send()
	mc.onConnectionLost(nil, nil)

	got := gathered(t, mc)
	for _, name := range []string{"broker_clients_connected", "broker_bytes_sent_total"} {
		if v, ok := got[name]; ok {
			t.Errorf("%s is still %v after the connection was lost", name, v)
		}
	}

	// They come back, and are listed once in the web UI.
	send()

	if got := gathered(t, mc); got["broker_clients_connected"] != 14 || got["broker_bytes_sent_total"] != 100 {
		t.Errorf("after reconnecting: %v", got)
	}

	listed := 0

	for _, info := range mc.metrics.GetRegistry().GetMetricsInfo() {
		if info.Name == "broker_clients_connected" {
			listed++
		}
	}

	if listed != 1 {
		t.Errorf("broker_clients_connected listed %d times", listed)
	}
}

// Messages arrive while Prometheus scrapes; -race checks the two do not collide.
func TestCounterUpdatesDuringScrape(t *testing.T) {
	mc := &MosquittoCollector{metrics: NewMosquittoMetrics()}
	publish(mc, "$SYS/broker/bytes/sent", "1")

	var wg sync.WaitGroup

	wg.Go(func() {
		for range 200 {
			publish(mc, "$SYS/broker/bytes/sent", "2")
		}
	})

	for range 200 {
		gathered(t, mc)
	}

	wg.Wait()
}
