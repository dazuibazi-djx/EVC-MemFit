package coordinator

import (
	"os"
	"strconv"
	"strings"

	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

const requireTaskContractsEnv = "YAK_EGHTP_REQUIRE_TASK_CONTRACTS"
const strictPreconditionsEnv = "YAK_EGHTP_STRICT_PRECONDITIONS"
const maxConsecutiveNoProgressEnv = "YAK_EGHTP_MAX_CONSECUTIVE_NO_PROGRESS"
const defaultMaxConsecutiveNoProgress = 3

const taskContractRequirementPrompt = `
<task_evidence_contract_requirement>
每个可执行叶任务必须填写 contract，且 required_evidence 至少包含一项。
required_evidence 必须声明 id、proof_type，并按任务需要补充 tool_names、source_task_ids、content_contains 或 min_count。
依赖前置发现的任务必须通过 preconditions 引用真实 node_id，并声明 expected_effects。
必须且只能有一个终态叶任务使用 completion_role=final_objective；它的 required_evidence 必须包含至少一个大小写不敏感的 content_contains 目标匹配，例如 flag{。
其他叶任务使用 completion_role=intermediate。终态 expected_effects 仅作状态充分性提示，目标 content_contains 才是不可放宽的终态证据门禁。
常规渗透计划保持 3–5 个关键叶任务；只有存在明确独立阶段时才继续拆分，禁止把普通 HTTP 请求、单个参数或格式整理拆成独立叶任务。
缺少 contract 或 required_evidence 的计划无效，必须修正计划后重新提交。
</task_evidence_contract_requirement>`

func taskContractsRequired() bool {
	return envEnabled(requireTaskContractsEnv)
}

func envEnabled(name string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(name))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

func strictContractPreconditions() bool {
	return envEnabled(strictPreconditionsEnv)
}

func maxConsecutiveNoProgress() int {
	raw := strings.TrimSpace(os.Getenv(maxConsecutiveNoProgressEnv))
	if raw == "" {
		return defaultMaxConsecutiveNoProgress
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < 1 {
		return defaultMaxConsecutiveNoProgress
	}
	return value
}

type planContractSummary struct {
	Event                string  `json:"event"`
	TotalExecutableTasks int     `json:"total_executable_tasks"`
	ContractedTasks      int     `json:"contracted_tasks"`
	ValidContractTasks   int     `json:"valid_contract_tasks"`
	FinalObjectiveTasks  int     `json:"final_objective_tasks"`
	UniqueFinalObjective bool    `json:"unique_final_objective"`
	Coverage             float64 `json:"coverage"`
	Passed               bool    `json:"passed"`
}

func summarizePlanContracts(p *Plan) planContractSummary {
	summary := planContractSummary{Event: "plan_contract_summary"}
	if p == nil {
		return summary
	}
	summary.TotalExecutableTasks = len(p.Tasks)
	for _, task := range p.Tasks {
		if task.Contract != nil {
			summary.ContractedTasks++
		}
		if penteststate.ValidateRequiredTaskContract(task.Contract) == nil {
			summary.ValidContractTasks++
		}
		if penteststate.CompletionRoleOf(task.Contract) == penteststate.CompletionRoleFinalObjective {
			summary.FinalObjectiveTasks++
		}
	}
	if summary.TotalExecutableTasks > 0 {
		summary.Coverage = float64(summary.ValidContractTasks) / float64(summary.TotalExecutableTasks)
	}
	summary.UniqueFinalObjective = summary.FinalObjectiveTasks == 1
	summary.Passed = summary.TotalExecutableTasks > 0 && summary.UniqueFinalObjective &&
		summary.ValidContractTasks == summary.TotalExecutableTasks
	return summary
}
