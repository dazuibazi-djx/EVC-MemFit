# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_idor_todos","todo_delta":{"add":[{"id":"fuzz-username-path","text":"对 GET /password/\u003cusername\u003e 的路径段 username 做相似值 fuzz（test、相邻值、大小写、类型变异、不存在用户），比较状态/长度/字段差异。来源：recon 结论 ev-entry-list；验收：do_http_request 批量输出含 status_code_distribution，差异被记录为 ev-idor-diff。"},{"id":"fuzz-user-id-field","text":"对 POST /password/test 的隐藏字段 user_id（基线 10032）做相邻值、边界值、类型变异 fuzz，比较状态/长度/字段差异。来源：recon 结论 ev-entry-list；验收：do_http_request 批量输出含 status_code_distribution，差异被记录为 ev-idor-diff。"}],"current":"fuzz-username-path"}}
```

