# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"ep_delete","outcome":"resolved","reason":"POST /sku_delete.php id=999999 → 302 Location: sku_system.php（无提示页、无 CSRF token），确认端点为 POST + id 参数直接删除并跳转；为避免破坏数据未删除真实记录 id=1，实际越权删除验证留给 vuln_test。","refs":["call_00_79JKWLgtPI04jAcA8LoG8781"]}]}}
```

