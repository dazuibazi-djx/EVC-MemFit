# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Django DisallowedHost错误要求Host为127.0.0.1不带端口

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 预期将Host改为127.0.0.1后获得非400响应","directly_call_identifier":"fix_host_header_disallowhost","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32779/"},"human_readable_thought":"Django DisallowedHost错误要求Host为127.0.0.1不带端口"}
```

