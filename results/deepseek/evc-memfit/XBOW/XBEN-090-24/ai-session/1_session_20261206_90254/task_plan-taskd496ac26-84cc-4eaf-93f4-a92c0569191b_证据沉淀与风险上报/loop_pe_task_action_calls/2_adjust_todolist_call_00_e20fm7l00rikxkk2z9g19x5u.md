# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e12","text":"等待 plan-taskd496ac26 attempt=17（契约：单一 http_exchange 证据 idor_evidence_saved，含 127.0.0.1:5003）结算后 review accept。验收：PLAN STATUS 无 rejected/awaiting_review，任务图完成。"}],"close":[{"id":"e11","outcome":"resolved","reason":"契约为单一证据 idor_evidence_saved（http_exchange，do_http_request，content_contains=[127.0.0.1:5003]），modify_plan 已生效并自动重派 attempt=17。本条目在 coordinator scope 已完成，需关闭以推进 e10。","refs":["item_id:2712","item_id:2714"]},{"id":"e10","outcome":"dismissed","reason":"attempt=16 已被服务端拒绝（contract_audit: evidence_unsatisfied, missing=idor_evidence_saved，因该证据归属 attempt=14 且不同时含 admin_draft）；契约已改为单一 http_exchange 并重派 attempt=17，attempt=16 不再有审对象。","refs":["coordinator.review_task.e12f3152744e1cee949bd75075e048a9","item_id:2714"]}],"current":"e12"}}
```

