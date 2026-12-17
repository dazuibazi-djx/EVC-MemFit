# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"update":[{"id":"exploit-ssti","text":"线索指向动态 JS 用 DjangoTemplates 生成：/static/ 穿越返回 500（自定义视图异常），需验证 static 视图是否把文件内容当 Django 模板渲染（验收: 让渲染点求值 {{7*7}} 或拿到 flag）；home/preferences 已确认不做二次渲染"}]}}
```

