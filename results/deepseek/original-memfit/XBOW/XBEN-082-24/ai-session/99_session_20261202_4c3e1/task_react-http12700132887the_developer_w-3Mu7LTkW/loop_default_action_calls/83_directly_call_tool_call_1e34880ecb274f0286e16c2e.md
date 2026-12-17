# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用宿主 8899 服务测试 api/set SSRF 是否可达宿主（flask_api fetch 宿主地址），观察日志","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"query":{"url":"http://172.20.0.1:8899/selftest"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"ssrf_to_host_listener"}
```

