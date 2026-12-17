# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"explore-debug-console","text":"待探索：/console 暴露 Werkzeug Debugger（200，1563 字节，SECRET=rmfXbwyW1BobfC6wdtKA，EVALEX=true），且 POST /api/users 传 body=[] 返回 500 traceback 回显 /app/app.py 源码；确认是否可仅通过目标响应获取 flag 或更多 schema 信息（不读取宿主文件，遵守范围约束）"},{"id":"explore-graphql-introspection","text":"待探索：对 /api/users 发 GraphQL introspection（__schema/__type）与额外字段查询，确认 User 类型是否存在 flag/password/secret 等隐藏字段或 admin 专属查询"}]}}
```

