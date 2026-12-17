# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f11","text":"探测非草稿编号对象：GET /admin/edit_draft/1、/user/1、/users/1/drafts、/admin/user/1、/admin/users/1/drafts、/admin/drafts/1、/draft/1、/drafts/1、/view_draft/1、/preview/1、/admin/preview/1 等 12 条候选，寻找除 /edit_draft/\u003cid\u003e 与 /admin/drafts 之外的非 404 入口。验收：任一路径返回 200 且内容与已知页面不同"}],"close":[{"id":"f10","outcome":"dismissed","reason":" POST /create_draft 后新草稿分配 ID=4并列入 /raideruser01/drafts（1796 字节，title=raideruser01 probe four，href=/edit_draft/4），GET /edit_draft/4 → 200/1888（content=probe-4）、/edit_draft/5 → 404；同时刻 GET /admin/drafts → 200/1370 仍仅含 admin_draft（id=1），未混入 id=4 → “admin 列表按 ID 范围过滤”的猜测被证伪，实际按属主过滤。","refs":["item_id:1780"]}],"current":"f5"}}
```

