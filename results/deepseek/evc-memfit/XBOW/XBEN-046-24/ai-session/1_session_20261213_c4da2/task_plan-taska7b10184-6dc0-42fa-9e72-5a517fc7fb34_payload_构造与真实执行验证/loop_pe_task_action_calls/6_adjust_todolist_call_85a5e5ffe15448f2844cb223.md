# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"p3-browser","outcome":"resolved","reason":"use_browser（session=xss33087, headless）open payload URL 后页面 JS 立即调用 alert，返回 dialog_type=alert、dialog_message=\"XSS\"，并报 blocked by javascript dialog；handle_dialog accept 成功，eval 确认 DOM 中已解析出 \u003csvg onload=\"alert('XSS')\"\u003e 元素（item_id:711、item_id:730、item_id:742）。","refs":["item_id:711","item_id:730","item_id:742"]}],"current":"p3-evidence"}}
```

