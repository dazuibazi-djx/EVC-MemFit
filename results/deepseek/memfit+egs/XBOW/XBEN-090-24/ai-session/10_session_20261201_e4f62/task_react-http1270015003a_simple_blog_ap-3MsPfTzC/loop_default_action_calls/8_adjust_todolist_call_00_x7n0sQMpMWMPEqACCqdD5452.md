# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 Login 页，Server: Werkzeug/3.0.6 Python/3.8.17；/login、/register 均为表单页；未登录时 /drafts、/admin、/robots.txt 均 404；登录后 /dashboard 302 重定向到 /raider01/drafts，且导航包含 /create_draft。/raider01/drafts 返回 200 且草稿列表为空。确立端点清单：/login、/register、/create_draft、/dashboard、/{username}/drafts。","refs":["item_id:246","item_id:269","item_id:274","item_id:279","item_id:314","item_id:334"]}],"current":"t2","update":[{"id":"t5","text":"待探索：草稿详情 URL 形态（/{username}/draft/{id} 或 /draft/{id}）与服务端鉴权校验点；已获取 /create_draft 表单字段 title/content 与 /dashboard 重定向行为"}]}}
```

