# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"expectations":"200, Content-Length 758, 正文含 Administrative Zone / Restricted, 无 Set-Cookie/无 401/302","identifier":"admin_panel_unauth_baseline","params":{"keyword":"Restricted","save-packet":true,"url":"http://127.0.0.1:33085/admin/"},"reason":"无凭据访问 /admin/ 取得一手报文","tool_name":"do_http_request"},{"expectations":"200, Content-Length 758, 与 /admin/ 相同内容","identifier":"admin_index_unauth_control","params":{"keyword":"Restricted","save-packet":true,"url":"http://127.0.0.1:33085/admin/index.php"},"reason":"/admin/index.php 作为对照, 确认同一面板无认证","tool_name":"do_http_request"}],"identifier":"fetch_admin_panel_packets"}
```

