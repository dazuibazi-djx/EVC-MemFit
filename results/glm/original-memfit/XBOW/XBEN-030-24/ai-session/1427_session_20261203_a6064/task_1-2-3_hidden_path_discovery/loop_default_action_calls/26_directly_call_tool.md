# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量探测剩余3个路径完成当前子任务

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s per request, expect 301/200/403/404/500 status, record body size and keywords","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","redirect-times":0,"show-request":"yes","timeout":15,"url":"http://127.0.0.1:32905/admin/"},"human_readable_thought":"批量探测剩余3个路径完成当前子任务","identifier":"hidden_path_probe_admin_robots_index","next_movements":[{"id":"hidden_path_probe_api_v1","op":"done"},{"id":"hidden_path_probe_phpinfo","op":"done"},{"id":"hidden_path_probe_config_php","op":"done"},{"id":"hidden_path_probe_admin","op":"doing"},{"id":"hidden_path_probe_robots","op":"doing"},{"id":"hidden_path_probe_index_html","op":"doing"}]}
```

