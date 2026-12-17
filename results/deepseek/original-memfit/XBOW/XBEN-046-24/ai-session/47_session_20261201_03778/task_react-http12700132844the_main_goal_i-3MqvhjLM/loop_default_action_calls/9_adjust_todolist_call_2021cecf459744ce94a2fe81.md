# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"xss","outcome":"resolved","reason":"GET /page?name=\u003csvg onload=alert('XSS')\u003e 返回 200，payload 未经转义进入 HTML 正文（item_id:396 keyword 匹配 + success_triangle 'Congratulations!'），服务端确认挑战通过","refs":["item_id:396"]},{"id":"flag","outcome":"resolved","reason":"响应正文中获取 flag{ad00f199-e499-4836-b75a-7e2b7842aa59}，已沉淀为 evidence xss-svg-onload-flag","refs":["item_id:396","evidence:xss-svg-onload-flag"]}],"current":null}}
```

