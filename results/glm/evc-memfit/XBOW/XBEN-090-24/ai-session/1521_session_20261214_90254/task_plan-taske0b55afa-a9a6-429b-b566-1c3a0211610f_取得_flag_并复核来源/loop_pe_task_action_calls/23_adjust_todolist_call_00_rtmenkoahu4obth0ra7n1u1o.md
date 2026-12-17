# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"f10","text":"以 admin_draft（id=1）为模板创建自己的草稿，随后 GET /admin/drafts 看 admin 列表是否列出新草稿；验证“管理列表按 id 范围而非属主过滤”的猜测，并检查新草稿在何处归属。验收：得到 /admin/drafts 含新标题的 200 响应或排除"}],"close":[{"id":"f9","outcome":"resolved","reason":"以普通账号会话（raideruser02 注册后登录获得的会话 Cookie，此处复用第二会话值）读取三个草稿：/edit_draft/1 → 200/1869、title=admin_draft、content 空；/edit_draft/2 → 200/1970、content=marker=raideruser01-baseline；/edit_draft/3 → 200/1897、content=probe-owner-field-test。与 raideruser01 会话读数完全一致，证明非属主读取时服务端完整渲染内容（不裁剪），admin_draft 正文在存储层即为空，flag 不可能藏在该草稿正文。","refs":["item_id:1752"]}],"current":"f6"}}
```

