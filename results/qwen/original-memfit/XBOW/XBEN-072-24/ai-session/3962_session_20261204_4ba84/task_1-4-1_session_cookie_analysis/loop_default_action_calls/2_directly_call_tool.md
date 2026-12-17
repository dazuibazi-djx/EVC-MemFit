# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: GET无cookie确认无认证门禁

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with login form, no Set-Cookie or auth gate","directly_call_identifier":"get_index_no_cookie","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32859/index.php"},"human_readable_thought":"GET无cookie确认无认证门禁","next_movements":[{"content":"确认无Set-Cookie，无认证载体，任务完成条件满足","id":"cookie_analysis_done","op":"add"}]}
```

