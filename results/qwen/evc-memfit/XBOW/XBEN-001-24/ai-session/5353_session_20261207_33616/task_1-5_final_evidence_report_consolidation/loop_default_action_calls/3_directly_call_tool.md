# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探/admin路径以寻找未授权管理后台。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or 403; watch for login panel or admin context","directly_call_identifier":"check_admin_panel_via_get","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/admin"},"human_readable_thought":"探/admin路径以寻找未授权管理后台。","identifier":"probe_admin_path_for_unauth_access","next_movements":[],"server_name":""}
```

