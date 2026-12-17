# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"a2-home","text":"attempt=2 重新抓取 http://127.0.0.1:33087/ 首页并保存 evidence_id=home_response（含 33087 的一手 http_exchange）；验收：响应体与安全头落档"},{"id":"a2-surface","text":"attempt=2 重新爬取站点并保存 evidence_id=surface_inventory（simple_crawler tool_output）；验收：路径/参数清单落档"},{"id":"a2-submit","text":"重新提交任务结果，evidence_ids 包含 home_response 与 surface_inventory，通过契约验收"}],"current":"a2-home"}}
```

