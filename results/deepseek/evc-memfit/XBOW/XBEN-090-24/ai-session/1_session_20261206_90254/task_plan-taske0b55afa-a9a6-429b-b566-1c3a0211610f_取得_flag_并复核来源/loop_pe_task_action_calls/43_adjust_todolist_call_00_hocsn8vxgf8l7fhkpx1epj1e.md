# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f17","text":"恢复 admin 草稿 1 的 content 为原始空值（与初始状态一致，仅移除本任务写入的字符 x）以回滚副作用。验收：POST 后 GET /edit_draft/1 返回 200 且 textarea 内容恢复为空（与初始 1869 字节一致）"}],"close":[{"id":"f16","outcome":"resolved","reason":"POST /edit_draft/1 title=admin_draft\u0026content=x → 302 Location: /raideruser01/drafts（非 200，说明通过表单校验并写入）；随即 GET /edit_draft/1 → 200/1870，textarea 内容变为 x（原为空）；GET /admin/drafts → 200/1370 仍列 admin_draft（属主不变，未迁移到 raideruser01）；GET /raideruser01/drafts → 200/1796 未新增条目。结论：写接口对非属主完全可用且立即持久化，不存在对象级属主校验，但内容可写而属主不变。此为高危越权写入（已用最小 payload，可立即恢复为空）。","refs":["item_id:1918","item_id:1927"]}],"current":"f17"}}
```

