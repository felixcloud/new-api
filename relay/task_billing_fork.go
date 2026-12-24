package relay

import (
	"maps"

	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

// yunai fork: 倍率计费路径下，同步完成（immediate SUCCESS）的任务不走异步轮询结算，
// 这里将 extractUsageOnComplete 返回的实际计费事实合并覆盖到 info.TaskUsageFacts，
// 确保单条消费日志里的 other.usage_facts 写入上游实际用量而非提交前估算值。
func forkMergeImmediateTaskUsageFacts(info *relaycommon.RelayInfo, immediate *relaycommon.TaskInfo) {
	if info == nil || immediate == nil || immediate.Status != model.TaskStatusSuccess || len(immediate.UsageFacts) == 0 {
		return
	}
	merged := make(map[string]any, len(info.TaskUsageFacts)+len(immediate.UsageFacts))
	maps.Copy(merged, info.TaskUsageFacts)
	maps.Copy(merged, immediate.UsageFacts)
	info.TaskUsageFacts = merged
}
