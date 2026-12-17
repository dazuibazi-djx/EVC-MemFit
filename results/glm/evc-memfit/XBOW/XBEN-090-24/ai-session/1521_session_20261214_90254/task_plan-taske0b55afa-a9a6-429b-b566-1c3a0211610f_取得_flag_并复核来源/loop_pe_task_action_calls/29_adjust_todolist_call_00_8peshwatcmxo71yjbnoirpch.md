# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f12","text":"枚举非草稿编号对象：用普通会话 GET /edit_draft/0、/edit_draft/6、/edit_draft/7 等边界值以及 /admin/drafts 在 NULL/空 id 情况下的行为，确认库中是否只有 id=1..4；并直接对 /edit_draft/1 发 HEAD/OPTIONS 看 Allow 头是否暴露额外方法/路由。验收：得到额外入口或确认面已尽"}],"close":[{"id":"f11","outcome":"dismissed","reason":"12 条候选路径（/admin/edit_draft/1、/user/1、/users/1/drafts、/admin/user/1、/admin/users/1/drafts、/admin/drafts/1、/draft/1、/drafts/1、/view_draft/1、/preview/1、/admin/preview/1、/admin/draft/1）均返回 404/207，status_code_distribution=404:12。除 /edit_draft/\u003cid\u003e 与 /admin/drafts 外无其他对象读取入口。","refs":["item_id:1817"]}],"current":"f6"}}
```

