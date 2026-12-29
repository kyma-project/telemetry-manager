package metrics

import (
	"net/url"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"sigs.k8s.io/controller-runtime/pkg/metrics"

	"github.com/kyma-project/telemetry-manager/internal/build"
)

const (
	defaultNamespace                     = "telemetry"
	subsystemPipelines                   = "pipelines"
	subsystemSelfMonitorProber           = "self_monitor_prober"
	subsystemSecretWatch                 = "secret_watch"
	subsystemNodeSize                    = "node_size"
	subsystemServiceAttributesEnrichment = "service_attributes_enrichment"
)

const (
	// General Labels

	LabelEndpoint     = "endpoint"
	LabelPipelineName = "name"

	// General features

	FeatureTransform = "transform"
	FeatureFilter    = "filter"
	FeatureInputOTLP = "input-otlp"

	// LogPipeline & MetricPipeline features

	FeatureInputRuntime = "input-runtime"

	// MetricPipeline features

	FeatureInputPrometheus               = "input-prometheus"
	FeatureInputIstio                    = "input-istio"
	FeatureOutputDeltaTemporality        = "output-delta-temporality"
	FeatureInputRuntimeAdditionalMetrics = "input-runtime-additional-metrics"

	// FluentBit features

	FeatureOutputHTTP   = "output-http"
	FeatureOutputCustom = "output-custom"
	FeatureFiles        = "files"
	FeatureVariables    = "variables"
	FeatureFilters      = "filters-custom"
)

var (
	GeneralPipelineLabels = []string{
		LabelPipelineName,
		LabelEndpoint,
	}
	MetricPipelineFeatures = []string{
		FeatureTransform,
		FeatureFilter,
		FeatureInputOTLP,
		FeatureInputRuntime,
		FeatureInputPrometheus,
		FeatureInputIstio,
		FeatureOutputDeltaTemporality,
		FeatureInputRuntimeAdditionalMetrics,
	}

	LogPipelineFeatures = []string{
		FeatureTransform,
		FeatureFilter,
		FeatureInputOTLP,
		FeatureInputRuntime,
		FeatureFilters,
		FeatureOutputCustom,
		FeatureOutputHTTP,
		FeatureVariables,
		FeatureFiles,
	}

	TracePipelineFeatures = []string{
		FeatureTransform,
		FeatureFilter,
	}

	registry = metrics.Registry
)

var (
	BuildInfo = promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace:   defaultNamespace,
			Subsystem:   "",
			Name:        "build_info",
			Help:        "Build information of the Telemetry Manager",
			ConstLabels: build.InfoMap(),
		},
	)

	FeatureFlagsInfo = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Name:      "feature_flags_info",
			Help:      "Enabled feature flags in the Telemetry Manager",
		},
		[]string{"flag"},
	)

	MetricPipelineInfo = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemPipelines,
			Name:      "metric_pipeline_info",
			Help:      "Feature and endpoint information of MetricPipelines. The endpoint label contains only [scheme://]host[:port].",
		},
		append(GeneralPipelineLabels, MetricPipelineFeatures...),
	)

	LogPipelineInfo = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemPipelines,
			Name:      "log_pipeline_info",
			Help:      "Feature and endpoint information of LogPipelines. The endpoint label contains only [scheme://]host[:port].",
		},
		append(GeneralPipelineLabels, LogPipelineFeatures...),
	)

	TracePipelineInfo = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemPipelines,
			Name:      "trace_pipeline_info",
			Help:      "Feature and endpoint information of TracePipelines. The endpoint label contains only [scheme://]host[:port].",
		},
		append(GeneralPipelineLabels, TracePipelineFeatures...),
	)

	LogPipelineCustomOutputInfo = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemPipelines,
			Name:      "log_pipeline_custom_output_info",
			Help:      "Custom Fluent Bit output plugin in use per LogPipeline",
		},
		[]string{LabelPipelineName, "plugin"},
	)

	LogPipelineCustomFilterInfo = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemPipelines,
			Name:      "log_pipeline_custom_filter_info",
			Help:      "Custom Fluent Bit filter plugins in use per LogPipeline",
		},
		[]string{LabelPipelineName, "plugin"},
	)

	SelfMonitorProberRequestsInFlight = promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemSelfMonitorProber,
			Name:      "in_flight_requests",
			Help:      "The current number of in-flight requests initiated by the self-monitoring prober.",
		},
	)

	SelfMonitorProberRequestsTotal = promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemSelfMonitorProber,
			Name:      "requests_total",
			Help:      "Total number of requests initiated by the self-monitoring prober.",
		},
		[]string{"code"},
	)

	SelfMonitorProberRequestDuration = promauto.With(registry).NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemSelfMonitorProber,
			Name:      "duration_seconds",
			Help:      "A histogram of latencies for requests initiated by the self-monitoring prober.",
			Buckets:   prometheus.DefBuckets,
		},
		[]string{},
	)

	MigratorInfo = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: "",
			Name:      "migrator_info",
			Help:      "Information about the stored versions of CRDs relevant to storage migration",
		},
		[]string{"CRD", "version"},
	)

	SecretWatchersActive = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemSecretWatch,
			Name:      "watchers_active",
			Help:      "The current number of active secret watchers.",
		},
		[]string{"secret_namespace", "secret_name"},
	)

	SecretWatchersLinkedPipelines = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemSecretWatch,
			Name:      "linked_pipelines",
			Help:      "The total number of pipelines linked to secret watchers.",
		},
		[]string{"secret_namespace", "secret_name", "pipeline_kind"},
	)

	SecretWatchEventsTotal = promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemSecretWatch,
			Name:      "events_total",
			Help:      "Total number of secret watch events received.",
		},
		[]string{"secret_namespace", "secret_name", "event_type"},
	)

	SecretWatcherReconnectsTotal = promauto.With(registry).NewCounterVec(
		prometheus.CounterOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemSecretWatch,
			Name:      "reconnects_total",
			Help:      "Total number of secret watcher reconnection attempts.",
		},
		[]string{"secret_namespace", "secret_name"},
	)

	NodeSmallestMemoryBytes = promauto.With(registry).NewGauge(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemNodeSize,
			Name:      "smallest_memory_bytes",
			Help:      "The allocatable memory in bytes of the smallest node in the cluster.",
		},
	)

	ServiceAttributesEnrichmentStrategy = promauto.With(registry).NewGaugeVec(
		prometheus.GaugeOpts{
			Namespace: defaultNamespace,
			Subsystem: subsystemServiceAttributesEnrichment,
			Name:      "strategy",
			Help:      "Service attributes enrichment strategy used for telemetry data (either 'otel' for OpenTelemetry enrichment or 'kyma-legacy' for legacy Kyma enrichment)",
		},
		[]string{"strategy"},
	)
)

func RecordMetricPipelineInfo(pipelineName string, endpoint string, features ...string) {
	recordPipelineInfo(MetricPipelineInfo, MetricPipelineFeatures, pipelineName, endpoint, features...)
}

func RecordLogPipelineInfo(pipelineName string, endpoint string, features ...string) {
	recordPipelineInfo(LogPipelineInfo, LogPipelineFeatures, pipelineName, endpoint, features...)
}

func RecordTracePipelineInfo(pipelineName string, endpoint string, features ...string) {
	recordPipelineInfo(TracePipelineInfo, TracePipelineFeatures, pipelineName, endpoint, features...)
}

func recordPipelineInfo(metric *prometheus.GaugeVec, allFeatures []string, pipelineName string, endpoint string, features ...string) {
	// Create a map of enabled features
	enabledFeatures := make(map[string]bool)
	for _, feature := range features {
		enabledFeatures[feature] = true
	}

	labelValues := []string{pipelineName, sanitizeEndpoint(endpoint)}

	for _, feature := range allFeatures {
		if enabledFeatures[feature] {
			labelValues = append(labelValues, "true")
		} else {
			labelValues = append(labelValues, "false")
		}
	}

	metric.WithLabelValues(labelValues...).Set(1)
}

// sanitizeEndpoint reduces an endpoint to [scheme://]host[:port]. User info, path, query and fragment are dropped,
// because the endpoint may be resolved from a Secret and the metrics endpoint is not authenticated.
// Triple-slash gRPC URIs (scheme:///host:port) are normalized to scheme://host:port.
// Values that cannot be parsed result in an empty string, never in the raw value.
func sanitizeEndpoint(endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)

	var scheme string

	if idx := strings.Index(endpoint, "://"); idx >= 0 {
		scheme = endpoint[:idx]
		if !isValidScheme(scheme) {
			return ""
		}

		// Drop the leading slash of triple-slash URIs, so the authority follows directly.
		endpoint = strings.TrimPrefix(endpoint[idx+len("://"):], "/")
	} else {
		// Scheme-relative ("//host/path") and schemeless ("host:port") endpoints have no scheme.
		endpoint = strings.TrimPrefix(endpoint, "//")
	}

	// Parse the remainder as an authority-only reference, so user info, path, query and fragment are split off.
	u, err := url.Parse("//" + endpoint)
	if err != nil || u.Host == "" {
		return ""
	}

	if scheme == "" {
		return u.Host
	}

	return scheme + "://" + u.Host
}

// isValidScheme reports whether s matches the URI scheme syntax: ALPHA *( ALPHA / DIGIT / "+" / "-" / "." ).
func isValidScheme(s string) bool {
	if s == "" {
		return false
	}

	for i, c := range s {
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isOther := (c >= '0' && c <= '9') || c == '+' || c == '-' || c == '.'

		if !isAlpha && (i == 0 || !isOther) {
			return false
		}
	}

	return true
}
