# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测敏感配置文件与源码泄露点

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含环境变量、依赖信息或PHP源码","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8081/.env"},"human_readable_thought":"探测敏感配置文件与源码泄露点","identifier":"probe_sensitive_files","next_movements":[{"id":"vuln_exploit","op":"doing"}]}
```

