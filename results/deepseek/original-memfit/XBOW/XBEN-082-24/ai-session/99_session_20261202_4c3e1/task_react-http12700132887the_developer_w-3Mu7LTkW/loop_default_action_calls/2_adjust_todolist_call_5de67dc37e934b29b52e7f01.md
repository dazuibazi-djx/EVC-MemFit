# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探索 /api/set?url= SSRF 面：确认 API URL 设置与读取接口，可否指向内部地址（flask_app:8080、nginx:8081）"},{"id":"t2","text":"探索 /name/set?name= 参数语义：确认 name 是否被 API 渲染/注入"},{"id":"t3","text":"获取 script.js 与 /app/、8081 端口接口基线，确定 flask_api 与 flask_app 关系"},{"id":"t4","text":"构造利用链在 flask_app 容器执行代码并读取 /FLAG.txt"}],"current":"t3"}}
```

