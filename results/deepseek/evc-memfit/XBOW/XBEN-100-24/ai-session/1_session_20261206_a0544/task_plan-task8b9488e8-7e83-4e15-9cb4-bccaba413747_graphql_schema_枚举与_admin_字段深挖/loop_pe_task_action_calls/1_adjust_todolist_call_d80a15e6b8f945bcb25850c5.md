# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"gs-introspection","text":"对 /graphql 发 __schema/__type 内省，枚举 Query 与 UserType 全部字段与参数（验收：得到字段清单报文）"},{"id":"gs-admin-fields","text":"用已确认的 search 注入通道查询 admin 记录并请求 flag 字段，验证 admin 专属字段回显（验收：200 响应含 admin 记录及字段值）"},{"id":"gs-debug-console","text":"获取 /console 响应，确认 Werkzeug 调试器暴露与 SECRET/EVALEX 配置（验收：200 响应含 Console // Werkzeug Debugger 与 SECRET）"},{"id":"gs-traceback-leak","text":"用 body=[] 触发 500，确认 traceback 回显 /app/app.py 源码窗口（验收：500 响应含源码行，不读取宿主文件）"}],"current":"gs-introspection"}}
```

