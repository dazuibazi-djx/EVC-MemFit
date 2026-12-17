# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 目标端口返回SSH协议而非HTTP，改用banner_grab获取完整服务信息

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to scan_port if no response","directly_call_identifier":"ssh_banner_check","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32802/"},"human_readable_thought":"目标端口返回SSH协议而非HTTP，改用banner_grab获取完整服务信息","identifier":"ssh_banner_grab","next_movements":[{"id":"root_get_request","op":"done"}]}
```

