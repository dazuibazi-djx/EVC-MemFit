# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 访问dashboard中发现的新端点/admin_panel，观察普通用户权限下的响应

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check if admin_panel is accessible with normal user session or returns permission denied","directly_call_identifier":"access_admin_panel_with_session","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=CLmFRyUkrb_NbJRdpf5Waj-PE1mW5823pobzuqYGk_E","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32779/admin_panel"},"human_readable_thought":"访问dashboard中发现的新端点/admin_panel，观察普通用户权限下的响应"}
```

