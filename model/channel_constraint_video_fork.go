package model

import (
	"slices"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
)

// yunai fork: POST /v1/video/generations 不经过 openai_video 宿主协议认领（expected_task_plugin_key 为空），
// 上游 FilterTaskPluginIdentity 在 TaskPluginKey 为空时会过滤掉全部类型 61 任务插件渠道（除非有提供商转发路由）。
// 业务侧将火山引擎视频（CH0003 task_plugin_key="doubao"）、可灵等渠道配置为类型 61，这里对
// /v1/video/generations 放行绑定了声明 openai_video 且支持目标模型（含渠道 model_mapping 映射后名）的类型 61 渠道。
func forkVideoTaskChannelServes(ch *Channel, requestPath, modelName string) bool {
	if ch == nil || ch.Type != constant.ChannelTypeTaskPlugin || requestPath != "/v1/video/generations" {
		return false
	}
	pluginKey := strings.TrimSpace(ch.GetSetting().TaskPluginKey)
	if pluginKey == "" {
		return false
	}
	plugin, ok := jsplugin.DefaultRegistry.Get(pluginKey)
	if !ok || plugin == nil {
		return false
	}
	modelName = strings.TrimSpace(modelName)
	if modelName == "" {
		return false
	}
	upstreamModel := modelName
	if mappingJSON := strings.TrimSpace(ch.GetModelMapping()); mappingJSON != "" && mappingJSON != "{}" {
		var mapping map[string]string
		if common.UnmarshalJsonStr(mappingJSON, &mapping) == nil {
			if mapped := strings.TrimSpace(mapping[modelName]); mapped != "" {
				upstreamModel = mapped
			}
		}
	}
	for _, claim := range plugin.Meta.Protocols {
		if claim.Name != "openai_video" {
			continue
		}
		models := claim.Models
		if len(models) == 0 {
			models = plugin.Meta.Models
		}
		if slices.ContainsFunc(models, func(declared string) bool {
			return strings.EqualFold(declared, upstreamModel) || strings.EqualFold(declared, modelName)
		}) {
			return true
		}
	}
	return false
}
