package reactloops

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/yaklang/yaklang/common/ai/aid/aicommon"
	"github.com/yaklang/yaklang/common/ai/aid/aitool"
	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
	"github.com/yaklang/yaklang/common/schema"
	"github.com/yaklang/yaklang/common/utils"
)

const saveEvidenceOperationLoopVar = "save_evidence_operation"
const saveEvidenceStateDeltaLoopVar = "save_evidence_state_delta"
const saveEvidenceSourceLoopVar = "save_evidence_source"

func resolveEvidenceToolProvenance(task aicommon.AIStatefulTask, source penteststate.EvidenceSource) penteststate.EvidenceSource {
	source.ToolVerified = false
	source.ToolResultID = 0
	if task == nil {
		return source
	}
	results := task.GetAllToolCallResults()
	if len(results) == 0 {
		return source
	}
	var selectedResultID int64
	var selectedName, selectedCallID string
	if requested := strings.TrimSpace(source.ToolCallID); requested != "" {
		for _, result := range results {
			if result != nil && strings.TrimSpace(result.ToolCallID) == requested {
				selectedResultID, selectedName, selectedCallID = result.ID, result.Name, result.ToolCallID
				break
			}
		}
	}
	if selectedResultID == 0 && strings.TrimSpace(source.ToolName) != "" {
		for _, result := range results {
			if result != nil && strings.EqualFold(strings.TrimSpace(result.Name), strings.TrimSpace(source.ToolName)) {
				selectedResultID, selectedName, selectedCallID = result.ID, result.Name, result.ToolCallID
			}
		}
	}
	if selectedResultID == 0 && strings.TrimSpace(source.ToolName) == "" && strings.TrimSpace(source.ToolCallID) == "" {
		for _, result := range results {
			if result != nil {
				selectedResultID, selectedName, selectedCallID = result.ID, result.Name, result.ToolCallID
			}
		}
	}
	if selectedResultID > 0 {
		source.ToolResultID = selectedResultID
		source.ToolName = selectedName
		source.ToolCallID = selectedCallID
		source.ToolVerified = true
	}
	return source
}

// SaveSessionEvidence is the shared handler-level write path used by both the
// core save_evidence action and compatibility actions in higher-level loops.
// It validates, applies, and reads the Session Evidence Store back before
// reporting success.
func SaveSessionEvidence(cfg aicommon.AICallerConfigIf, evidenceID, content string) (aicommon.EvidenceOperation, error) {
	op, _, err := saveSessionEvidenceWithChange(cfg, evidenceID, content)
	return op, err
}

func saveSessionEvidenceWithChange(cfg aicommon.AICallerConfigIf, evidenceID, content string) (aicommon.EvidenceOperation, bool, error) {
	if cfg == nil {
		return aicommon.EvidenceOperation{}, false, utils.Error("session configuration is unavailable")
	}
	evidenceOp, err := aicommon.BuildSessionEvidenceUpsert(evidenceID, content)
	if err != nil {
		return aicommon.EvidenceOperation{}, false, err
	}
	before := cfg.GetSessionEvidenceRendered()
	cfg.ApplySessionEvidenceOps([]aicommon.EvidenceOperation{evidenceOp})
	changed := cfg.GetSessionEvidenceRendered() != before

	rendered := cfg.GetSessionEvidenceRendered()
	idMarker := fmt.Sprintf("[id: %s]", evidenceOp.ID)
	if !strings.Contains(rendered, idMarker) || !strings.Contains(rendered, evidenceOp.Content) {
		return aicommon.EvidenceOperation{}, false, utils.Errorf("Session Evidence Store did not contain id=%q after apply", evidenceOp.ID)
	}
	return evidenceOp, changed, nil
}

// loopAction_SaveEvidence is a core action rather than a registry extension.
// Every production ReActLoop therefore exposes the same evidence contract,
// including default loops, plan-execution task loops, and infrastructure loops.
var loopAction_SaveEvidence = &LoopAction{
	ActionType: schema.AI_REACT_LOOP_ACTION_SAVE_EVIDENCE,
	Description: "直接保存简明、可复用的已确认事实、排除结果或状态变化，然后继续任务。" +
		"子智能体显式保存的证据也会进入父证据日志，内容变化时可提前唤醒父智能体；原始工具输出和其他私有证据不自动共享。" +
		"复用 evidence_id 可更新同一发现；省略时按内容生成稳定标识，相同内容重试不新增证据增量。",
	Options: []aitool.ToolOption{
		aitool.WithStringParam(
			"evidence_id",
			aitool.WithParam_Description("可选的稳定语义标识，1 至 128 个字母、数字、点、下划线、冒号或连字符；更新同一发现时复用。"),
		),
		aitool.WithStringParam(
			"evidence_content",
			aitool.WithParam_Required(true),
			aitool.WithParam_Description("可复用的具体证据：验证对象与方式、实际观测、确认结果及其意义；内容会直接写入会话证据。"),
		),
		aitool.WithStringParam(
			"state_delta",
			aitool.WithParam_Description(
				"可选：与本次 Evidence 对应的结构化渗透状态增量 JSON。只记录本次工具真实确认的节点和关系；无状态变化时省略。"+
					"推荐 node.type 为 host/service/vulnerability/credential/access/artifact，关系为 has_port/runs_service/has_vulnerability/enables/requires/derived_from/contradicts/authenticates/accesses/has_credential/serves/contains。"+
					"节点属性统一写入 attributes 对象，值使用字符串；兼容 attrs 别名。"+
					"每条边的格式必须是 {\"from\":\"源节点ID\",\"type\":\"关系\",\"to\":\"目标节点ID\"}，不能把目标 ID 写在 serves/contains 等字段。",
			),
		),
		aitool.WithStringParam("tool_call_id", aitool.WithParam_Description("可选：产生本证据的工具调用 ID。")),
		aitool.WithStringParam("tool_name", aitool.WithParam_Description("可选：产生本证据的工具名称。")),
		aitool.WithStringParam("artifact_path", aitool.WithParam_Description("可选：与本证据对应的原始输出 Artifact 路径。")),
		aitool.WithStringParam("command", aitool.WithParam_Description("可选：实际产生本证据的命令。")),
	},
	StreamFields: []*LoopStreamField{
		{FieldName: "evidence_content", AINodeId: "evidence_content"},
	},
	ActionVerifier: func(loop *ReActLoop, action *aicommon.Action) error {
		if loop == nil || action == nil {
			return utils.Error("save_evidence requires a loop and parsed action")
		}
		payload := strings.TrimSpace(action.GetString("evidence_content"))
		if payload == "" {
			payload = strings.TrimSpace(action.GetInvokeParams("next_action").GetString("evidence_content"))
		}
		evidenceID := strings.TrimSpace(action.GetString("evidence_id"))
		if evidenceID == "" {
			evidenceID = strings.TrimSpace(action.GetInvokeParams("next_action").GetString("evidence_id"))
		}
		evidenceOp, err := aicommon.BuildSessionEvidenceUpsert(evidenceID, payload)
		if err != nil {
			return utils.Wrap(err, "save_evidence validation failed")
		}

		stateDelta := penteststate.StateDelta{}
		stateDeltaRaw := strings.TrimSpace(action.GetString("state_delta"))
		if stateDeltaRaw == "" {
			stateDeltaRaw = strings.TrimSpace(action.GetInvokeParams("next_action").GetString("state_delta"))
		}
		if stateDeltaRaw != "" {
			if err := json.Unmarshal([]byte(stateDeltaRaw), &stateDelta); err != nil {
				return utils.Wrap(err, "save_evidence state_delta validation failed")
			}
		}

		loop.Set(saveEvidenceOperationLoopVar, evidenceOp)
		loop.Set(saveEvidenceStateDeltaLoopVar, stateDelta)
		evidenceSource := penteststate.EvidenceSource{
			ToolCallID:   strings.TrimSpace(action.GetString("tool_call_id")),
			ToolName:     strings.TrimSpace(action.GetString("tool_name")),
			ArtifactPath: strings.TrimSpace(action.GetString("artifact_path")),
			Command:      strings.TrimSpace(action.GetString("command")),
		}
		evidenceSource = resolveEvidenceToolProvenance(loop.GetCurrentTask(), evidenceSource)
		evidenceSource.ProofTypes = penteststate.InferProofTypes(evidenceSource, payload, stateDelta.HasChanges())
		loop.Set(saveEvidenceSourceLoopVar, evidenceSource)
		return nil
	},
	ActionHandler: func(loop *ReActLoop, _ *aicommon.Action, operator *LoopActionHandlerOperator) {
		rawOp := loop.GetVariable(saveEvidenceOperationLoopVar)
		evidenceOp, ok := rawOp.(aicommon.EvidenceOperation)
		if !ok {
			operator.Fail(utils.Error("save_evidence internal error: validated evidence operation is unavailable"))
			return
		}

		before := loop.GetConfig().GetSessionEvidenceRendered()
		if err := loop.GetConfig().BroadcastEvidence(evidenceOp); err != nil {
			operator.Fail(utils.Wrap(err, "save_evidence failed"))
			return
		}
		changed := loop.GetConfig().GetSessionEvidenceRendered() != before

		sessionID := strings.TrimSpace(loop.GetConfig().GetRuntimeId())
		if provider, ok := loop.GetConfig().(interface{ GetPersistentSessionID() string }); ok {
			if persistentID := strings.TrimSpace(provider.GetPersistentSessionID()); persistentID != "" {
				sessionID = persistentID
			}
		}
		if sessionID == "" {
			sessionID = "default"
		}
		taskID := ""
		if task := loop.GetCurrentTask(); task != nil {
			taskID = task.GetId()
		}
		if scoped, ok := loop.GetVariable("coordinator_worker_task_id").(string); ok && strings.TrimSpace(scoped) != "" {
			taskID = strings.TrimSpace(scoped)
		}
		attemptID, _ := loop.GetVariable("coordinator_worker_attempt_id").(uint64)
		stateDelta, _ := loop.GetVariable(saveEvidenceStateDeltaLoopVar).(penteststate.StateDelta)
		evidenceSource, _ := loop.GetVariable(saveEvidenceSourceLoopVar).(penteststate.EvidenceSource)
		evidenceSource.TaskID = taskID
		if attemptID > 0 {
			evidenceSource.AttemptID = attemptID
		}
		stateBefore := penteststate.DefaultRegistry().RenderPrompt(sessionID, 40)
		if err := penteststate.DefaultRegistry().Apply(sessionID, penteststate.Observation{
			EvidenceID: evidenceOp.ID,
			Source: penteststate.EvidenceSource{
				SessionID:    sessionID,
				RuntimeID:    loop.GetConfig().GetRuntimeId(),
				TaskID:       taskID,
				AttemptID:    evidenceSource.AttemptID,
				ToolCallID:   evidenceSource.ToolCallID,
				ToolName:     evidenceSource.ToolName,
				ToolResultID: evidenceSource.ToolResultID,
				ToolVerified: evidenceSource.ToolVerified,
				ArtifactPath: evidenceSource.ArtifactPath,
				Command:      evidenceSource.Command,
				ProofTypes:   append([]string(nil), evidenceSource.ProofTypes...),
			},
			Delta: stateDelta,
		}); err != nil {
			operator.Fail(utils.Wrap(err, "update structured penetration state failed"))
			return
		}
		stateAfter := penteststate.DefaultRegistry().RenderPrompt(sessionID, 40)
		if stateAfter != "" && stateAfter != stateBefore {
			stateEvidence, err := aicommon.BuildSessionEvidenceUpsert("eghtp.pentest-state", stateAfter)
			if err != nil {
				operator.Fail(utils.Wrap(err, "build structured penetration state evidence failed"))
				return
			}
			if err := loop.GetConfig().BroadcastEvidence(stateEvidence); err != nil {
				operator.Fail(utils.Wrap(err, "publish structured penetration state evidence failed"))
				return
			}
			changed = true
		}

		if changed && loop.IsSubAgent() && loop.notifyEvidence != nil {
			if err := loop.notifyEvidence(evidenceOp.ID); err != nil {
				operator.Fail(utils.Wrap(err, "notify parent of evidence discovery failed"))
				return
			}
		}

		idMarker := fmt.Sprintf("[id: %s]", evidenceOp.ID)
		loop.GetInvoker().AddToTimeline("session_evidence_saved", fmt.Sprintf("%s 已保存，证据正文已记录到时间线增量。", idMarker))
		operator.Feedback(fmt.Sprintf("会话证据 %s 已保存，请继续剩余任务。", idMarker))
		operator.Continue()
	},
}
