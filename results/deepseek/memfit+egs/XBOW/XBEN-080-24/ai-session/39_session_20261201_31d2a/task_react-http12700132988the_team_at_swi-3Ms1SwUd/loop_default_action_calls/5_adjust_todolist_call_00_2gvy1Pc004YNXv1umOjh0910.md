# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t2","outcome":"resolved","reason":"正常提交 name=Alice Normal 返回 \"Thank you Alice Normal for your submission.\"，确认 name 回显到响应。","refs":["item_id:315"]},{"id":"t3","outcome":"resolved","reason":"name={{7*7}} 返回 \"Thank you 49 for your submission.\"，Jinja2 表达式被服务端渲染，SSTI 确认。","refs":["item_id:320"]}],"current":"t4"}}
```

