package reactloops

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/yaklang/yaklang/common/ai/aid/aicommon"
)

func TestUnavailableActionErrorHasStableClassification(t *testing.T) {
	err := actionTypeResolutionError("wait_messages", []string{"finish"}, "not advertised")
	require.True(t, isUnavailableActionError(err))
	require.Contains(t, err.Error(), "ACTION_SCHEMA_UNAVAILABLE")
	require.False(t, unavailableActionShouldAbort(err, 2, false))
	require.True(t, unavailableActionShouldAbort(err, recoverableFailureLimit, true))
}

func TestRecoverableActionBudgetIsConsecutiveAndResetsAfterSuccess(t *testing.T) {
	loop := &ReActLoop{}
	missing := aicommon.NewRecoverableError(errors.New("action resolution failed: requested=wait_messages"))

	for attempt := 1; attempt <= recoverableFailureLimit; attempt++ {
		got, exhausted := loop.noteRecoverableFailure("wait_messages", missing)
		require.Equal(t, attempt, got)
		require.Equal(t, attempt == recoverableFailureLimit, exhausted)
	}

	resetRecoverableLoopFailureCounters(loop)
	got, exhausted := loop.noteRecoverableFailure("wait_messages", missing)
	require.Equal(t, 1, got)
	require.False(t, exhausted)
}

func TestUnavailableActionBudgetUsesRequestedActionAndStableCategory(t *testing.T) {
	loop := &ReActLoop{}
	for attempt := 1; attempt <= recoverableFailureLimit; attempt++ {
		// The advertised action list can change between model turns. It must not
		// split the failure streak or make the guard miss a stuck action.
		err := actionTypeResolutionError(
			"wait_messages",
			[]string{"finish", fmt.Sprintf("available_action_%d", attempt)},
			"not advertised in this turn",
		)
		got, exhausted := loop.noteRecoverableFailure("<model-response>", err)
		require.Equal(t, attempt, got)
		require.Equal(t, attempt == recoverableFailureLimit, exhausted)
	}

	other, exhausted := loop.noteRecoverableFailure(
		"<model-response>",
		actionTypeResolutionError("list_files", []string{"finish"}, "not advertised"),
	)
	require.Equal(t, 1, other, "different requested actions must have independent streaks")
	require.False(t, exhausted)
}
