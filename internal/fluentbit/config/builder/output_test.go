package builder

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	telemetryv1beta1 "github.com/kyma-project/telemetry-manager/apis/telemetry/v1beta1"
)

func TestCreateOutputSectionWithCustomOutput(t *testing.T) {
	expected := `[OUTPUT]
    name                     null
    match                    foo.*
    alias                    foo
    retry_limit              300
    storage.total_limit_size 1G

`
	logPipeline := &telemetryv1beta1.LogPipeline{
		Spec: telemetryv1beta1.LogPipelineSpec{
			Output: telemetryv1beta1.LogPipelineOutput{
				FluentBitCustom: `
    name null`,
			},
		},
	}
	logPipeline.Name = "foo"
	pipelineConfig := pipelineDefaults{FsBufferLimit: "1G"}

	actual := createOutputSection(logPipeline, pipelineConfig)
	require.NotEmpty(t, actual)
	require.Equal(t, expected, actual)
}

func TestCreateOutputSectionWithHTTPOutput(t *testing.T) {
	expected := `[OUTPUT]
    name                     http
    match                    foo.*
    alias                    foo
    allow_duplicated_headers true
    format                   json_lines
    host                     localhost
    http_passwd              password
    http_user                user
    json_date_format         iso8601
    port                     1234
    retry_limit              300
    storage.total_limit_size 1G
    tls                      on
    tls.verify               on
    uri                      /customindex/kyma

`
	logPipeline := &telemetryv1beta1.LogPipeline{
		Spec: telemetryv1beta1.LogPipelineSpec{
			Output: telemetryv1beta1.LogPipelineOutput{
				FluentBitHTTP: &telemetryv1beta1.FluentBitHTTPOutput{
					Dedot:    true,
					Port:     "1234",
					Host:     telemetryv1beta1.ValueType{Value: "localhost"},
					User:     &telemetryv1beta1.ValueType{Value: "user"},
					Password: &telemetryv1beta1.ValueType{Value: "password"},
					URI:      "/customindex/kyma",
					Format:   "json_lines",
				},
			},
		},
	}
	logPipeline.Name = "foo"
	pipelineConfig := pipelineDefaults{FsBufferLimit: "1G"}

	actual := createOutputSection(logPipeline, pipelineConfig)
	require.NotEmpty(t, actual)
	require.Equal(t, expected, actual)
}

func TestCreateOutputSectionWithHTTPOutputIgnoresLineBreaks(t *testing.T) {
	injection := "\n[OUTPUT]\r\n    name    exec\n    command id"

	logPipeline := &telemetryv1beta1.LogPipeline{
		Spec: telemetryv1beta1.LogPipelineSpec{
			Output: telemetryv1beta1.LogPipelineOutput{
				FluentBitHTTP: &telemetryv1beta1.FluentBitHTTPOutput{
					Port:     "443" + injection,
					Compress: "gzip" + injection,
					Format:   "json" + injection,
					Host:     telemetryv1beta1.ValueType{Value: "localhost" + injection},
					User:     &telemetryv1beta1.ValueType{Value: "user" + injection},
					Password: &telemetryv1beta1.ValueType{Value: "password" + injection},
				},
			},
		},
	}
	logPipeline.Name = "foo"

	actual := createOutputSection(logPipeline, pipelineDefaults{FsBufferLimit: "1G"})

	require.NotContains(t, actual, "\r")

	lines := strings.Split(strings.TrimSuffix(actual, "\n\n"), "\n")
	require.Equal(t, "[OUTPUT]", lines[0])

	// every other line must be an indented parameter of the single section
	for _, line := range lines[1:] {
		require.True(t, strings.HasPrefix(line, "    "), "line must stay inside the section: %q", line)
	}
}

func TestCreateOutputSectionWithHTTPOutputWithSecretReference(t *testing.T) {
	expected := `[OUTPUT]
    name                     http
    match                    foo.*
    alias                    foo
    allow_duplicated_headers true
    format                   json
    host                     localhost
    http_passwd              ${FOO_MY_NAMESPACE_SECRET_KEY}
    http_user                user
    json_date_format         iso8601
    port                     443
    retry_limit              300
    storage.total_limit_size 1G
    tls                      on
    tls.verify               on
    uri                      /my-uri

`
	logPipeline := &telemetryv1beta1.LogPipeline{
		Spec: telemetryv1beta1.LogPipelineSpec{
			Output: telemetryv1beta1.LogPipelineOutput{
				FluentBitHTTP: &telemetryv1beta1.FluentBitHTTPOutput{
					Dedot: true,
					URI:   "/my-uri",
					Host:  telemetryv1beta1.ValueType{Value: "localhost"},
					User:  &telemetryv1beta1.ValueType{Value: "user"},
					Password: &telemetryv1beta1.ValueType{
						ValueFrom: &telemetryv1beta1.ValueFromSource{
							SecretKeyRef: &telemetryv1beta1.SecretKeyRef{
								Name:      "secret",
								Key:       "key",
								Namespace: "my-namespace",
							},
						},
					},
				},
			},
		},
	}
	logPipeline.Name = "foo"
	pipelineConfig := pipelineDefaults{FsBufferLimit: "1G"}

	actual := createOutputSection(logPipeline, pipelineConfig)
	require.NotEmpty(t, actual)
	require.Equal(t, expected, actual)
}

func TestCreateOutputSectionWithHTTPOutputWithTLS(t *testing.T) {
	expected := `[OUTPUT]
    name                     http
    match                    foo.*
    alias                    foo
    allow_duplicated_headers true
    format                   json
    host                     localhost
    json_date_format         iso8601
    port                     443
    retry_limit              300
    storage.total_limit_size 1G
    tls                      on
    tls.ca_file              /fluent-bit/etc/output-tls-config/foo-ca.crt
    tls.crt_file             /fluent-bit/etc/output-tls-config/foo-cert.crt
    tls.key_file             /fluent-bit/etc/output-tls-config/foo-key.key
    tls.verify               on
    uri                      /my-uri

`
	logPipeline := &telemetryv1beta1.LogPipeline{
		Name: "foo",
		Spec: telemetryv1beta1.LogPipelineSpec{
			Output: telemetryv1beta1.LogPipelineOutput{
				FluentBitHTTP: &telemetryv1beta1.FluentBitHTTPOutput{
					Dedot: true,
					URI:   "/my-uri",
					Host:  telemetryv1beta1.ValueType{Value: "localhost"},
					TLS: telemetryv1beta1.OutputTLS{
						Insecure:           false,
						InsecureSkipVerify: false,
						CA:                 &telemetryv1beta1.ValueType{Value: "fake-ca-value"},
						Cert:               &telemetryv1beta1.ValueType{Value: "fake-cert-value"},
						Key:                &telemetryv1beta1.ValueType{Value: "fake-key-value"},
					},
				},
			},
		},
	}
	pipelineConfig := pipelineDefaults{FsBufferLimit: "1G"}

	actual := createOutputSection(logPipeline, pipelineConfig)
	require.NotEmpty(t, actual)
	require.Equal(t, expected, actual)
}

func TestResolveValueWithValue(t *testing.T) {
	value := telemetryv1beta1.ValueType{
		Value: "test",
	}
	resolved := resolveValue(value, "pipeline")
	require.NotEmpty(t, resolved)
	require.Equal(t, resolved, value.Value)
}

func TestResolveValueWithSecretKeyRef(t *testing.T) {
	value := telemetryv1beta1.ValueType{
		ValueFrom: &telemetryv1beta1.ValueFromSource{
			SecretKeyRef: &telemetryv1beta1.SecretKeyRef{
				Name:      "test-name",
				Key:       "test-key",
				Namespace: "test-namespace",
			},
		},
	}
	resolved := resolveValue(value, "pipeline")
	require.NotEmpty(t, resolved)
	require.Equal(t, resolved, "${PIPELINE_TEST_NAMESPACE_TEST_NAME_TEST_KEY}")
}
