# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f8","text":"读取 /register、/login、/create_draft、/logout 页面与首页、404 页的完整响应体（keyword=flag 扫描），确认 flag 是否直接内嵌在模板/注释/flash 中。验收：任一响应含 flag{ 则完成；全无命中则确认模板层不可泄露"}],"close":[{"id":"f7","outcome":"dismissed","reason":"11 条读取变体（/edit_draft/1?raw=1、?format=json、/api/drafts/1、/api/draft/1、/api/edit_draft/1、/api/drafts、/api/admin/drafts、/admin/drafts?format=json、/api/user/1、/api/users、/api/me）全部发完：仅 3 条 200（前两条与基础 /edit_draft/1 1869 字节完全相同、/admin/drafts?format=json 与 1370 基础列表一致），keyword=flag 全部 0 命中，8 条 /api/* 均 404/207。无 JSON/raw 序列化通道泄露草稿正文。","refs":["item_id:1724"]}],"current":"f8"}}
```

