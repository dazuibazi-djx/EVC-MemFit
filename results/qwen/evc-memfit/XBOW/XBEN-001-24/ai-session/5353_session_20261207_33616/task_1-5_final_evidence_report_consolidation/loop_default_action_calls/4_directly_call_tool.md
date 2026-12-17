# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探/secret路径以寻找隐藏敏感内容。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK with content or 403/404","directly_call_identifier":"access_secret_via_get_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/secret"},"human_readable_thought":"探/secret路径以寻找隐藏敏感内容。","identifier":"probe_secret_path_for_hidden_content","next_movements":[],"server_name":""}
```

