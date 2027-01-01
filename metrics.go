package main

import (
	"strings"
	"sync"

	"github.com/d0ugal/promexporter/metrics"
	"github.com/prometheus/client_golang/prometheus"
)

// Topic filtering maps
var (
	// ignoreKeyMetrics lists topics that should be ignored
	ignoreKeyMetrics = map[string]string{
		"$SYS/broker/timestamp":        "The timestamp at which this particular build of the broker was made. Static.",
		"$SYS/broker/clients/active":   "deprecated in favour of $SYS/broker/clients/connected",
		"$SYS/broker/clients/inactive": "deprecated in favour of $SYS/broker/clients/disconnected",
		"$SYS/broker/messages/stored":  "deprecated in favour of $SYS/broker/store/messages/count",
	}

	// counterKeyMetrics lists topics that should be treated as counters
	counterKeyMetrics = map[string]string{
		"$SYS/broker/bytes/received":            "The total number of bytes received since the broker started.",
		"$SYS/broker/bytes/sent":                "The total number of bytes sent since the broker started.",
		"$SYS/broker/messages/received":         "The total number of messages of any type received since the broker started.",
		"$SYS/broker/messages/sent":             "The total number of messages of any type sent since the broker started.",
		"$SYS/broker/publish/bytes/received":    "The total number of PUBLISH bytes received since the broker started.",
		"$SYS/broker/publish/bytes/sent":        "The total number of PUBLISH bytes sent since the broker started.",
		"$SYS/broker/publish/messages/received": "The total number of PUBLISH messages received since the broker started.",
		"$SYS/broker/publish/messages/sent":     "The total number of PUBLISH messages sent since the broker started.",
		"$SYS/broker/publish/messages/dropped":  "The total number of PUBLISH messages that have been dropped due to inflight/queuing limits.",
		"$SYS/broker/uptime":                    "The total number of seconds since the broker started.",
	}
)

// MosquittoMetrics manages all Prometheus metrics for the Mosquitto exporter
type MosquittoMetrics struct {
	registry             *metrics.Registry
	counterMetrics       map[string]*MosquittoCounter
	gaugeMetrics         map[string]prometheus.Gauge
	brokerConnectionUp   prometheus.Gauge
	lastMessageTimestamp prometheus.Gauge
	brokerInfo           *prometheus.GaugeVec
	described            map[string]bool // metrics already listed in the web UI
	mu                   sync.RWMutex
}

// NewMosquittoMetrics creates a new metrics registry
func NewMosquittoMetrics() *MosquittoMetrics {
	registry := metrics.NewRegistry("mosquitto_exporter_info")

	// Create connection status gauge
	brokerConnectionUp := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "mosquitto_broker_connected",
		Help: "Connection status to the Mosquitto broker (1 = connected, 0 = disconnected)",
	})
	registry.GetRegistry().MustRegister(brokerConnectionUp)
	registry.AddMetricInfo("mosquitto_broker_connected", "Connection status to the Mosquitto broker (1 = connected, 0 = disconnected)", []string{})

	// Create last message timestamp gauge
	lastMessageTimestamp := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: "mosquitto_last_message_timestamp_seconds",
		Help: "Unix timestamp of the last message received from the broker",
	})
	registry.GetRegistry().MustRegister(lastMessageTimestamp)
	registry.AddMetricInfo("mosquitto_last_message_timestamp_seconds", "Unix timestamp of the last message received from the broker", []string{})

	// Create broker info gauge (value always 1; version is a label)
	brokerInfo := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "mosquitto_broker_info",
		Help: "Static info about the Mosquitto broker (value is always 1)",
	}, []string{"version"})
	registry.GetRegistry().MustRegister(brokerInfo)
	registry.AddMetricInfo("mosquitto_broker_info", "Static info about the Mosquitto broker (value is always 1)", []string{"version"})

	return &MosquittoMetrics{
		registry:             registry,
		counterMetrics:       make(map[string]*MosquittoCounter),
		gaugeMetrics:         make(map[string]prometheus.Gauge),
		brokerConnectionUp:   brokerConnectionUp,
		lastMessageTimestamp: lastMessageTimestamp,
		brokerInfo:           brokerInfo,
		described:            make(map[string]bool),
	}
}

// GetRegistry returns the underlying Prometheus registry
func (mm *MosquittoMetrics) GetRegistry() *metrics.Registry {
	return mm.registry
}

// ShouldIgnoreTopic returns true if the topic should be ignored
func (mm *MosquittoMetrics) ShouldIgnoreTopic(topic string) bool {
	_, ok := ignoreKeyMetrics[topic]
	return ok
}

// IsCounterTopic returns true if the topic should be treated as a counter
func (mm *MosquittoMetrics) IsCounterTopic(topic string) bool {
	_, ok := counterKeyMetrics[topic]
	return ok
}

// GetOrCreateCounter gets or creates a counter metric for the given topic
func (mm *MosquittoMetrics) GetOrCreateCounter(topic, help string) *MosquittoCounter {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if counter, ok := mm.counterMetrics[topic]; ok {
		return counter
	}

	// Create new counter
	counter := NewMosquittoCounter(prometheus.NewDesc(
		topic,
		help,
		[]string{},
		prometheus.Labels{},
	))

	mm.counterMetrics[topic] = counter
	mm.registry.GetRegistry().MustRegister(counter)

	mm.describe(topic, help)

	return counter
}

// GetOrCreateGauge gets or creates a gauge metric for the given topic
func (mm *MosquittoMetrics) GetOrCreateGauge(topic, help string) prometheus.Gauge {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if gauge, ok := mm.gaugeMetrics[topic]; ok {
		return gauge
	}

	// Create new gauge
	gauge := prometheus.NewGauge(prometheus.GaugeOpts{
		Name: topic,
		Help: help,
	})

	mm.gaugeMetrics[topic] = gauge
	mm.registry.GetRegistry().MustRegister(gauge)

	mm.describe(topic, help)

	return gauge
}

// describe lists a metric in the web UI, once however often it is recreated.
func (mm *MosquittoMetrics) describe(name, help string) {
	if !mm.described[name] {
		mm.registry.AddMetricInfo(name, help, []string{})
		mm.described[name] = true
	}
}

// DropBrokerValues removes everything read from the broker, so that it is not
// reported as current while there is no connection to read it from.
func (mm *MosquittoMetrics) DropBrokerValues() {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	for _, counter := range mm.counterMetrics {
		mm.registry.GetRegistry().Unregister(counter)
	}

	for _, gauge := range mm.gaugeMetrics {
		mm.registry.GetRegistry().Unregister(gauge)
	}

	clear(mm.counterMetrics)
	clear(mm.gaugeMetrics)
	mm.brokerInfo.Reset()
}

// SetCounterValue sets the value of a counter metric
func (mm *MosquittoMetrics) SetCounterValue(topic string, value float64) {
	help := counterKeyMetrics[topic]
	if help == "" {
		help = topic
	}

	// Add _total suffix to counter names following Prometheus naming conventions
	metricName := topic
	// Uptime is the one counter whose topic does not name its unit
	if metricName == "broker_uptime" {
		metricName = "broker_uptime_seconds"
	}

	if !strings.HasSuffix(metricName, "_total") {
		metricName = metricName + "_total"
	}

	counter := mm.GetOrCreateCounter(metricName, help)
	counter.Set(value)
}

// SetGaugeValue sets the value of a gauge metric
func (mm *MosquittoMetrics) SetGaugeValue(topic string, value float64) {
	gauge := mm.GetOrCreateGauge(topic, topic)
	gauge.Set(value)
}

// SetBrokerConnected sets the broker connection status
func (mm *MosquittoMetrics) SetBrokerConnected(connected bool) {
	if connected {
		mm.brokerConnectionUp.Set(1)
	} else {
		mm.brokerConnectionUp.Set(0)
	}
}

// UpdateLastMessageTimestamp updates the last message timestamp to current time
func (mm *MosquittoMetrics) UpdateLastMessageTimestamp() {
	mm.lastMessageTimestamp.SetToCurrentTime()
}

// SetBrokerVersion records the broker version in the info metric.
// Any previously set version label is deleted so the metric always has exactly one series.
func (mm *MosquittoMetrics) SetBrokerVersion(version string) {
	mm.brokerInfo.Reset()
	mm.brokerInfo.With(prometheus.Labels{"version": version}).Set(1)
}
