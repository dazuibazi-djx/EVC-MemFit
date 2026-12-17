# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e16","text":"等待 plan-taskd496ac26 attempt=18 结算：该 attempt 需在同一 attempt 内 do_http_request + save_evidence(全新 id) + submit；结算后 review accept。验收：PLAN STATUS 无 rejected/awaiting_review。"}],"close":[{"id":"e15","outcome":"resolved","reason":"retry_task 已完成，系统重派 plan-taskd496ac26 attempt=18（Timeline item_id:2799 显示 PLAN_TASK_DISPATCH Attempt: 18）。拒因根因（submit 引用已淘汰 evidence id）已在 retry reason 中明确要求新 attempt 内重建证据并使用全新 evidence_id。","refs":["item_id:2798","item_id:2799"]},{"id":"e14","outcome":"resolved","reason":"已尝试将契约改为 state_change 被服务端拒（final_objective 契约要求至少一个机器可校验的 content_contains 目标），因此保持 idor_evidence_saved（http_exchange，do_http_request，content_contains=[127.0.0.1:5003]）；真正根因是 submit 引用已淘汰 evidence id，应由新 attempt 内重建证据解决。","refs":["coordinator.modify_plan.3385d2e217536e85acd2f5819451d4e0","item_id:2790"]}],"current":"e16"}}
```

