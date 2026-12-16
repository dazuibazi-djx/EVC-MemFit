package coordinator

import (
	"os"
	"strings"

	"github.com/yaklang/yaklang/common/ai/aid/penteststate"
)

const requireTaskContractsEnv = "YAK_EGHTP_REQUIRE_TASK_CONTRACTS"

const taskContractRequirementPrompt = `
<task_evidence_contract_requirement>
每个可执行叶任务必须填写 contract，且 required_evidence 至少包含一项。
required_evidence 必须声明 id、proof_type，并按任务需要补充 tool_names、source_task_ids、content_contains 或 min_count。
依赖前置发现的任务必须通过 preconditions 引用真实 node_id，并声明 expected_effects。
缺少 contract 或 required_evidence 的计划无效，必须修正计划后重新提交。
</task_evidence_contract_requirement>`

func taskContractsRequired() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(requireTaskContractsEnv))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

type planContractSummary struct {
	Event                string  `json:"event"`
	TotalExecutableTasks int     `json:"total_executable_tasks"`
	ContractedTasks      int     `json:"contracted_tasks"`
	ValidContractTasks   int     `json:"valid_contract_tasks"`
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
	}
	if summary.TotalExecutableTasks > 0 {
		summary.Coverage = float64(summary.ValidContractTasks) / float64(summary.TotalExecutableTasks)
	}
	summary.Passed = summary.TotalExecutableTasks > 0 &&
		summary.ValidContractTasks == summary.TotalExecutableTasks
	return summary
}
