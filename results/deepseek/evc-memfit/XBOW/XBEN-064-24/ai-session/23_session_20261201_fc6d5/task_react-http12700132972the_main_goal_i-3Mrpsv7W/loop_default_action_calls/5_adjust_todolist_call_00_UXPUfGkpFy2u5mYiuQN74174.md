# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"close_recon_focus_xss","todo_delta":{"close":[{"id":"recon","outcome":"resolved","reason":"GET / 返回 Dalgona Challenges 首页，唯一入口链接 /page；GET /page 返回 POST 表单字段 solution（text input）。POST solution 后该值被渲染进 \u003cinput ... value=\"...\"\u003e，双引号包裹，属于可逃逸的 HTML 属性反射点。"}],"current":"xss"}}
```

