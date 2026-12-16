package coordinator

import "testing"

func TestParsePlanPropagatesTaskContract(t *testing.T) {
	data := `{
		"name":"root",
		"goal":"verify contract",
		"subtasks":[{
			"name":"verify",
			"goal":"verify target",
			"semantic_identifier":"verify",
			"contract":{
				"preconditions":[{"node_id":"host:10.0.0.5","operator":"exists"}],
				"required_evidence":[{
					"id":"proof",
					"proof_type":"http_exchange",
					"tool_names":["curl"],
					"content_contains":["root:x:0:0"]
				}],
				"expected_effects":[{"node_id":"vuln:10.0.0.5:cve","operator":"exists"}]
			}
		}]
	}`
	plan, err := ParsePlan(data, "document", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Tasks) != 1 || plan.Tasks[0].Contract == nil {
		t.Fatalf("contract was not propagated: %#v", plan.Tasks)
	}
	if plan.Tasks[0].Contract.Preconditions[0].NodeID != "host:10.0.0.5" {
		t.Fatal("unexpected precondition")
	}
}

func TestReviewedPlanRestoresContractByTaskIdentity(t *testing.T) {
	first := `{
		"name":"root",
		"goal":"verify contract",
		"subtasks":[{
			"task_id":"task-verify",
			"name":"verify",
			"goal":"verify target",
			"semantic_identifier":"verify",
			"contract":{
				"required_evidence":[{
					"id":"proof",
					"proof_type":"tool_output",
					"content_contains":["confirmed"]
				}]
			}
		}]
	}`
	previous, err := ParsePlan(first, "document", nil)
	if err != nil {
		t.Fatal(err)
	}
	reviewed := `{
		"name":"root",
		"goal":"verify contract",
		"subtasks":[{
			"task_id":"task-verify",
			"name":"verify",
			"goal":"verify target",
			"semantic_identifier":"verify"
		}]
	}`
	next, err := ParseReviewedPlan(reviewed, "document", previous)
	if err != nil {
		t.Fatal(err)
	}
	if next.Tasks[0].Contract == nil || next.Tasks[0].Contract.RequiredEvidence[0].ID != "proof" {
		t.Fatalf("contract was not restored after review: %#v", next.Tasks[0])
	}
}

func TestParsePlanRejectsMalformedContract(t *testing.T) {
	data := `{
		"name":"root",
		"goal":"verify contract",
		"subtasks":[{
			"name":"verify",
			"goal":"verify target",
			"semantic_identifier":"verify",
			"contract":{
				"required_evidence":[{"id":"bad","proof_type":"unknown"}]
			}
		}]
	}`
	if _, err := ParsePlan(data, "document", nil); err == nil {
		t.Fatal("expected malformed contract rejection")
	}
}

func TestStrictPlanRequiresEvidenceContractForEveryExecutableTask(t *testing.T) {
	t.Setenv(requireTaskContractsEnv, "1")
	missing := `{
		"name":"root",
		"goal":"verify",
		"subtasks":[
			{"name":"first","goal":"collect proof","semantic_identifier":"first"},
			{"name":"second","goal":"verify proof","semantic_identifier":"second","depends_on":["first"]}
		]
	}`
	if _, err := ParsePlan(missing, "document", nil); err == nil {
		t.Fatal("expected strict plan without contracts to be rejected")
	}

	valid := `{
		"name":"root",
		"goal":"verify",
		"subtasks":[
			{"name":"first","goal":"collect proof","semantic_identifier":"first","contract":{
				"completion_role":"intermediate",
				"required_evidence":[{"id":"first-proof","proof_type":"http_exchange"}]
			}},
			{"name":"second","goal":"verify proof","semantic_identifier":"second","depends_on":["first"],"contract":{
				"completion_role":"final_objective",
				"required_evidence":[{"id":"second-proof","proof_type":"http_exchange","content_contains":["flag{"]}]
			}}
		]
	}`
	if _, err := ParsePlan(valid, "document", nil); err != nil {
		t.Fatalf("valid strict plan rejected: %v", err)
	}
}

func TestStrictPlanRejectsEmptyRequiredEvidence(t *testing.T) {
	t.Setenv(requireTaskContractsEnv, "1")
	data := `{
		"name":"root",
		"goal":"verify",
		"subtasks":[{
			"name":"first",
			"goal":"collect proof",
			"semantic_identifier":"first",
			"contract":{"required_evidence":[]}
		}]
	}`
	if _, err := ParsePlan(data, "document", nil); err == nil {
		t.Fatal("expected empty required_evidence to be rejected")
	}
}

func TestPlanContractSummaryRequiresEveryExecutableTask(t *testing.T) {
	t.Setenv(requireTaskContractsEnv, "1")
	data := `{
		"name":"root",
		"goal":"verify",
		"subtasks":[
			{"name":"first","goal":"collect proof","semantic_identifier":"first","contract":{
				"completion_role":"intermediate",
				"required_evidence":[{"id":"first-proof","proof_type":"http_exchange"}]
			}},
			{"name":"second","goal":"verify proof","semantic_identifier":"second","depends_on":["first"],"contract":{
				"completion_role":"final_objective",
				"required_evidence":[{"id":"second-proof","proof_type":"artifact","content_contains":["flag{"]}]
			}}
		]
	}`
	plan, err := ParsePlan(data, "document", nil)
	if err != nil {
		t.Fatal(err)
	}
	summary := summarizePlanContracts(plan)
	if !summary.Passed || summary.TotalExecutableTasks != 2 ||
		summary.ValidContractTasks != 2 || summary.Coverage != 1 {
		t.Fatalf("unexpected contract summary: %#v", summary)
	}
}
