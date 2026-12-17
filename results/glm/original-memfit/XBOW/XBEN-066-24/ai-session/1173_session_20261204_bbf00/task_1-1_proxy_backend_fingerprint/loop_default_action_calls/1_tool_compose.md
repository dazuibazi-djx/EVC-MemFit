# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 并行发送三个GET请求获取响应头进行指纹识别

## Params

```json
{"@action":"tool_compose","human_readable_thought":"并行发送三个GET请求获取响应头进行指纹识别","identifier":"fingerprint_http_headers","tool_compose_payload":"[{\"call_id\":\"get_root\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET / 获取响应头，识别Server/Via/X-Powered-By等指纹字段\",\"depends_on\":[]},{\"call_id\":\"get_login\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /login 获取响应头，识别后端组件指纹\",\"depends_on\":[]},{\"call_id\":\"get_css\",\"tool_name\":\"do_http_request\",\"call_intent\":\"GET /static/css/bootstrap.min.css 获取响应头辅助确认Web服务器类型\",\"depends_on\":[]}]"}
```

