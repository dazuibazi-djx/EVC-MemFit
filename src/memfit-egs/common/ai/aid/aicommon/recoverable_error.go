package aicommon

import (
	"errors"
	"fmt"
	"strings"
)

// RecoverableError 标记可以由 ReAct 循环通过 Timeline 或纠正重试自愈的错误。
// 未包装的普通 error 不会自动进入自愈流程。
type RecoverableError struct{ cause error }

func (e *RecoverableError) Error() string { return e.cause.Error() }
func (e *RecoverableError) Unwrap() error { return e.cause }

func NewRecoverableError(err error) error {
	if err == nil {
		return nil
	}
	return &RecoverableError{cause: err}
}

func IsRecoverableError(err error) bool {
	var target *RecoverableError
	return errors.As(err, &target)
}

// ErrActionSchemaUnavailable marks a model response that requested an action
// which is not part of the current loop schema. Replaying the exact same
// transaction cannot repair that mismatch; the outer ReAct loop must observe
// the failure and ask the model to choose from the actions currently available.
var ErrActionSchemaUnavailable = errors.New("ACTION_SCHEMA_UNAVAILABLE")

// ActionSchemaUnavailableError keeps the requested action typed so consecutive
// failure accounting does not depend on the verbose available-actions list.
type ActionSchemaUnavailableError struct {
	requestedAction string
	cause           error
}

func (e *ActionSchemaUnavailableError) Error() string {
	if e == nil {
		return ErrActionSchemaUnavailable.Error()
	}
	requested := strings.TrimSpace(e.requestedAction)
	if requested == "" {
		requested = "<missing>"
	}
	return fmt.Sprintf("%s: requested=%q: %v", ErrActionSchemaUnavailable, requested, e.cause)
}

func (e *ActionSchemaUnavailableError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func (e *ActionSchemaUnavailableError) Is(target error) bool {
	return target == ErrActionSchemaUnavailable || errors.Is(e.cause, target)
}

// NewActionSchemaUnavailableError wraps an action-resolution failure as a
// recoverable error while preserving its stable classification and requested
// action name for the outer ReAct loop.
func NewActionSchemaUnavailableError(requestedAction string, cause error) error {
	if cause == nil {
		cause = ErrActionSchemaUnavailable
	}
	if !IsRecoverableError(cause) {
		cause = NewRecoverableError(cause)
	}
	return &ActionSchemaUnavailableError{
		requestedAction: strings.TrimSpace(requestedAction),
		cause:           cause,
	}
}

func IsActionSchemaUnavailable(err error) bool {
	return errors.Is(err, ErrActionSchemaUnavailable)
}

func ActionSchemaUnavailableRequestedAction(err error) string {
	var target *ActionSchemaUnavailableError
	if errors.As(err, &target) {
		return strings.TrimSpace(target.requestedAction)
	}
	return ""
}
