# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"首页 GET http://127.0.0.1:32984/ 返回 200，响应头 Server: Werkzeug/3.0.3 Python/3.9.25，标题 \"SSTI Demo\"，表单 action=/greet 参数 name；爬虫确认 /greet 返回 200。应用指纹为 Flask/Jinja2 模板注入 Demo，入口确定为 /greet?name="}],"current":"t3","update":[{"id":"t2","text":"确认 /greet 参数 name 的 SSTI 行为：{{7*7}} 基线测试，并用 Flask/Jinja2 载荷枚举 config、内建函数，定位可读取 /tmp 下文件的能力"}]}}
```

