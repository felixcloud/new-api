package common

import "github.com/QuantumNous/new-api/common"

// yunai fork: POST /v1/video/generations 走 ValidateBasicTaskRequest -> TaskSubmitReq，
// 上游结构体只声明了 10 个固定字段，顶层传入的 resolution / ratio / dynamic_range 等参数会被静默丢弃，
// 导致阿里云百炼等模型静默回落默认 1080P。这里将白名单内的顶层视频参数合并到 Metadata（不覆盖显式 metadata 同名字段）。
var forkTopLevelTaskParamKeys = []string{
	"resolution",
	"ratio",
	"dynamic_range",
	"output_format",
	"reference_task_type",
	"return_last_frame",
	"audio",
	"generate_audio",
	"watermark",
	"seed",
	"prompt_extend",
	"shot_type",
	"negative_prompt",
}

func forkMergeTopLevelTaskParams(data []byte, t *TaskSubmitReq) {
	if len(data) == 0 || t == nil {
		return
	}
	var raw map[string]any
	if err := common.Unmarshal(data, &raw); err != nil || len(raw) == 0 {
		return
	}
	for _, key := range forkTopLevelTaskParamKeys {
		val, exists := raw[key]
		if !exists || val == nil {
			continue
		}
		if t.Metadata != nil {
			if _, hasMeta := t.Metadata[key]; hasMeta {
				continue
			}
		} else {
			t.Metadata = make(map[string]any)
		}
		t.Metadata[key] = val
	}
}
