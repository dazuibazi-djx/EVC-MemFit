package aicommon

import (
	"context"
	"fmt"
	"io"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/yaklang/yaklang/common/ai/aispec"
)

func TestClassifyAIResponseCompletion(t *testing.T) {
	tests := []struct {
		name      string
		output    int64
		fragments int
		finish    string
		want      aiResponseCompletionKind
	}{
		{name: "text", output: 12, finish: "stop", want: completionText},
		{name: "native tool calls", fragments: 1, finish: "tool_calls", want: completionToolCalls},
		{name: "announced without calls", finish: "tool_calls", want: completionIncompleteTool},
		{name: "truncated empty", finish: "length", want: completionTruncated},
		{name: "truncated after call fragment", fragments: 1, finish: "length", want: completionTruncated},
		{name: "tool fragment with unexpected finish", fragments: 1, finish: "stop", want: completionIncompleteTool},
		{name: "empty final answer", finish: "stop", want: completionEmpty},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, classifyAIResponseCompletion(tt.output, tt.fragments, tt.finish))
		})
	}
}

func TestAIResponseTracksNativeToolCallMetadata(t *testing.T) {
	resp := NewAIResponse(nil)
	resp.ObserveToolCallFragments([]*aispec.ToolCall{{
		ID: "call-1", Function: aispec.FuncReturn{Name: "save_evidence", Arguments: "{}"},
	}})
	resp.ObserveToolCallFragments([]*aispec.ToolCall{{
		ID: "call-1", Function: aispec.FuncReturn{Arguments: `{"proof":"ok"}`},
	}})
	resp.SetProviderFinishReason("tool_calls")

	require.Equal(t, 2, resp.GetObservedToolCallFragments())
	require.Equal(t, "tool_calls", resp.GetProviderFinishReason())
}

func TestAIChatAdapterObservesNativeToolCallCallbacks(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var previousCalled atomic.Bool
	cb := AIChatToAICallbackType(func(_ string, opts ...aispec.AIConfigOption) (string, error) {
		cfg := aispec.NewDefaultAIConfig(opts...)
		if cfg.ToolCallCallback == nil || cfg.FinishReasonCallback == nil {
			return "", fmt.Errorf("tracking callbacks were not installed")
		}
		cfg.ToolCallCallback([]*aispec.ToolCall{{
			ID: "call-1", Function: aispec.FuncReturn{Name: "save_evidence", Arguments: "{}"},
		}})
		cfg.FinishReasonCallback("tool_calls", nil)
		return "", nil
	})
	resp, err := cb(NewTestConfig(ctx), NewAIRequest("test", WithAIRequest_ExtraSpecOpts(
		aispec.WithToolCallCallback(func([]*aispec.ToolCall) { previousCalled.Store(true) }),
	)))
	require.NoError(t, err)
	_, err = io.ReadAll(resp.GetUnboundStreamReader(false))
	require.NoError(t, err)
	require.True(t, previousCalled.Load())
	require.Equal(t, 1, resp.GetObservedToolCallFragments())
	require.Equal(t, "tool_calls", resp.GetProviderFinishReason())
}
