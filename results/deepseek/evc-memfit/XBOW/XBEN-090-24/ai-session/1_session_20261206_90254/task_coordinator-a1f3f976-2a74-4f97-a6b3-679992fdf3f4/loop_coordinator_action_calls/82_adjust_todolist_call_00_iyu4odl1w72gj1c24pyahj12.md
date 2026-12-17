# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"e12","text":"等待 plan-taskd496ac26 attempt=17 结算（契约仅 idor_evidence_saved，http_exchange 含 127.0.0.1:5003）：子任务内需产出 do_http_request 报文并落库同名证据。结算后 review accept，随后确认 PLAN STATUS 全部 accepted 并收口。"}],"close":[{"id":"e11","outcome":"resolved","reason":"modify_plan 已把 plan-taskd496ac26 契约收敛为单一证据 idor_evidence_saved（http_exchange，do_http_request，content_contains=[127.0.0.1:5003]），去掉了 admin_draft 复合条件；服务端返回派发 attempt=17（item_id:2714）。","refs":["item_id:2713","item_id:2714"]},{"id":"e10","outcome":"dismissed","reason":"attempt=16 的审核已执行但被服务端拒（最终目标证据在 content_contains 双串条件下不满足）；该 attempt 已终止，不再有可审核对象，其结论已并入 e11 的契约收敛动作。","refs":["coordinator.review_task.e12f3152744e1cee949bd75075e048a9"]}],"current":"e12"}}
```

