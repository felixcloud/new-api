package model

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForkVideoTaskChannelServesOnVideoGenerations(t *testing.T) {
	const pluginKey = "fork-video-gen-test"
	const source = `
export const meta = {
  apiVersion: 1,
  key: "fork-video-gen-test",
  name: "Fork Video Test",
  version: "1.0.0",
  author: { name: "Test" },
  models: ["doubao-seedance-2-6-261215", "doubao-seedream-5-0-260128"],
  fetchMode: "per_task",
  protocols: [
    { name: "openai_video", models: ["doubao-seedance-2-6-261215"] },
    { name: "openai_image", models: ["doubao-seedream-5-0-260128"] },
  ],
};
export const protocols = {
  openai_video: { decodeRequest() { return { kind: "submit", model: "doubao-seedance-2-6-261215" }; }, render(_, task) { return task; } },
  openai_image: { decodeRequest() { return { kind: "submit", model: "doubao-seedream-5-0-260128" }; }, render(_, task) { return task; } },
};
export function buildSubmitRequest() { return { url: "https://example.com" }; }
export function parseSubmitResponse() { return { taskId: "t1" }; }
export function buildQueryRequest() { return { url: "https://example.com" }; }
export function parseTaskResult() { return { status: "SUCCESS" }; }
export function listArtifacts() { return []; }
export function buildContentRequest() { return { url: "https://example.com" }; }
`
	_, err := jsplugin.DefaultRegistry.Register(source, jsplugin.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { _ = jsplugin.DefaultRegistry.Unregister(pluginKey) })

	setting := `{"task_plugin_key":"fork-video-gen-test"}`
	mapping := `{"seedance-alias":"doubao-seedance-2-6-261215"}`
	ch := &Channel{
		Id:           990001,
		Type:         constant.ChannelTypeTaskPlugin,
		Status:       common.ChannelStatusEnabled,
		Setting:      &setting,
		ModelMapping: &mapping,
	}

	for _, tc := range []struct {
		name        string
		requestPath string
		modelName   string
		wantOK      bool
	}{
		{"allows declared video model on /v1/video/generations", "/v1/video/generations", "doubao-seedance-2-6-261215", true},
		{"allows mapped video model alias on /v1/video/generations", "/v1/video/generations", "seedance-alias", true},
		{"rejects image-only model on /v1/video/generations", "/v1/video/generations", "doubao-seedream-5-0-260128", false},
		{"rejects undeclared model on /v1/video/generations", "/v1/video/generations", "unknown-model", false},
		{"keeps blocking non-video paths", "/v1/chat/completions", "doubao-seedance-2-6-261215", false},
		{"keeps blocking empty request path", "", "doubao-seedance-2-6-261215", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filters := []dto.ChannelFilter{{
				Kind:        dto.FilterTaskPluginIdentity,
				RequestPath: tc.requestPath,
			}}
			ok, kind := ChannelSatisfiesFilters(ch, tc.modelName, filters)
			assert.Equal(t, tc.wantOK, ok)
			if tc.wantOK {
				assert.Equal(t, dto.ChannelFilterKind(""), kind)
			} else {
				assert.Equal(t, dto.FilterTaskPluginIdentity, kind)
			}
		})
	}
}
