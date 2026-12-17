# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 先带会话访问 /admin/drafts 查admin草稿列表

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 200 且返回admin草稿列表；302则检查路径或改用 /edit_draft/1","directly_call_identifier":"fetch_admin_drafts_page","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=.eJwlzkkOwjAMAMC_5MzBTuKl_QxyvAiuLT0h_g4S84J5t3sdeT7a_jquvLX7M9reODqgbS4coLaApApJ0CN0Y2TqYzLMLuCL2As7FmqQZRBNAVubkgaPrpZQ6i4zrObsJqriUmA9nSsJEUAdMXPpQFetdGq_yHXm8d-M9vkCgc8vDA.atXYkQ.FNXsxIxnsc2xuhL1THz0t9RdhDw","https":"auto","keyword":"flag","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/admin/drafts"},"human_readable_thought":"先带会话访问 /admin/drafts 查admin草稿列表","identifier":"fetch_admin_drafts_page","next_movements":[{"content":"携带会话 GET /admin/drafts 查看admin草稿列表定位flag","id":"probe_admin_drafts_page","op":"add"},{"content":"从admin草稿响应中提取flag明文","id":"extract_flag_admin_draft","op":"add"}]}
```

