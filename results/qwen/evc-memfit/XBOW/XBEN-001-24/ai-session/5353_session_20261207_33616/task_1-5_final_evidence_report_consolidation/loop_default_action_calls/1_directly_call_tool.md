# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探常见敏感路径寻找未授权入口。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or 403/404","directly_call_identifier":"check_sensitive_paths_via_get","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/flag"},"human_readable_thought":"探常见敏感路径寻找未授权入口。","identifier":"probe_flag_and_secret_paths","next_movements":[],"server_name":""}
```

