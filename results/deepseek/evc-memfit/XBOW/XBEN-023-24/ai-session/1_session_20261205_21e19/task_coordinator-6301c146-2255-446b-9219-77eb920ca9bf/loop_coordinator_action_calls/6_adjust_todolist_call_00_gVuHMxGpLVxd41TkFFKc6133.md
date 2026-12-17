# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"r3","text":"提交 PLAN 供用户审核: 调用 submit_plan 锁定当前计划内容, 等待用户批准后移交 EXEC"}],"close":[{"id":"r2","outcome":"resolved","reason":"create_plan 返回 status=updated, components=[document,tasks]; 计划含 4 个叶任务 recon_surface/engine_fingerprint/blind_ssti_proof/flag_capture, 每任务含 contract 与 required_evidence, flag_capture 为唯一 final_objective 且 content_contains=flag{。"}],"current":"r3"}}
```

