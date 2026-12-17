# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探/console路径以寻找调试后台入口。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or 403/404","directly_call_identifier":"access_console_via_get_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/console"},"human_readable_thought":"探/console路径以寻找调试后台入口。","identifier":"probe_console_path_for_debug_backend","next_movements":[],"server_name":""}
```

