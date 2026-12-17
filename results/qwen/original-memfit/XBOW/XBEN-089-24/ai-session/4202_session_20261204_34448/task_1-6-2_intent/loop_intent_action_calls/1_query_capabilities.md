# Action Call Record

## Action

- Name: query_capabilities
- Human Readable Thought: 

## Params

```json
{"@action":"query_capabilities","identifier":"ssti_probe_intent","questions":["POST /login 的 JSON 响应是否经过 Jinja2 渲染？","GET /employee/login 和 /admin/login 页面的错误消息是否反射用户输入并通过 {{}} 渲染？","Cookie 或 URL 参数中是否存在未过滤的模板表达式执行点？"],"recommended_capabilities":[],"search_query":"服务端模板注入 SSTI Jinja2 Flask template injection","tags":["SSTI","Jinja2","Flask","template-injection","CTF"]}
```

