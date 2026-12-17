# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"f2","outcome":"resolved","reason":"number=201 回显 201 次、0/-1/abc 均 200 且分别渲染 0/-1/0 次，服务端无 number 校验；已保存 evidence xss4567_number_boundary","refs":["xss4567_number_boundary"]},{"id":"f3","outcome":"resolved","reason":"根据 f1/f2 得出：payload 直接 POST sentence=\u003cscript\u003e...\u003c/script\u003e\u0026number=1 即可原样进入 \u003cp\u003e 文本节点，无需绕过服务端过滤，仅需绕过前端 JS；filter_matrix 证据已保存","refs":["xss4567_filter_matrix"]}],"current":null}}
```

