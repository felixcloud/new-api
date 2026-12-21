package common

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestForkTaskSubmitReqMergesTopLevelVideoParams(t *testing.T) {
	t.Run("folds whitelisted top-level video params into Metadata when absent", func(t *testing.T) {
		var req TaskSubmitReq
		payload := []byte(`{"model":"happywan-prime","prompt":"a ball","duration":4,"resolution":"480p","ratio":"16:9","dynamic_range":"sdr","output_format":"mp4","watermark":false,"unknown_extra":"ignored"}`)
		require.NoError(t, common.Unmarshal(payload, &req))
		assert.Equal(t, "happywan-prime", req.Model)
		assert.Equal(t, 4, req.Duration)
		require.NotNil(t, req.Metadata)
		assert.Equal(t, "480p", req.Metadata["resolution"])
		assert.Equal(t, "16:9", req.Metadata["ratio"])
		assert.Equal(t, "sdr", req.Metadata["dynamic_range"])
		assert.Equal(t, "mp4", req.Metadata["output_format"])
		assert.Equal(t, false, req.Metadata["watermark"])
		assert.NotContains(t, req.Metadata, "unknown_extra")
	})

	t.Run("explicit metadata keys win over top-level params including JSON string metadata", func(t *testing.T) {
		var req TaskSubmitReq
		payload := []byte(`{"model":"happywan","prompt":"a ball","resolution":"480p","ratio":"9:16","metadata":{"resolution":"720p"}}`)
		require.NoError(t, common.Unmarshal(payload, &req))
		assert.Equal(t, "720p", req.Metadata["resolution"])
		assert.Equal(t, "9:16", req.Metadata["ratio"])

		var strMetaReq TaskSubmitReq
		strPayload := []byte(`{"model":"happywan","prompt":"a ball","resolution":"480p","metadata":"{\"ratio\":\"1:1\"}"}`)
		require.NoError(t, common.Unmarshal(strPayload, &strMetaReq))
		assert.Equal(t, "480p", strMetaReq.Metadata["resolution"])
		assert.Equal(t, "1:1", strMetaReq.Metadata["ratio"])
	})

	t.Run("keeps Metadata nil when no metadata or top-level video params are supplied", func(t *testing.T) {
		var req TaskSubmitReq
		require.NoError(t, common.Unmarshal([]byte(`{"model":"happywan","prompt":"a ball","duration":4}`), &req))
		assert.Nil(t, req.Metadata)
	})
}
