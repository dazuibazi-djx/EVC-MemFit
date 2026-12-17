# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, success when HTTP 200 or 302 response with body returned","directly_call_identifier":"session_valid_cookie_root","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=2XuOqAsvK50TZLK_Lq1XpIDVXtRYoGMAFaivXUI7SvI","https":"auto","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32907/"},"next_movements":[{"content":"发送有效session到 / 的测试","id":"probe_session_valid","op":"add"},{"content":"发送无效/篡改session到 / 的测试","id":"probe_session_invalid","op":"add"},{"content":"发送无session到 / 的测试","id":"probe_session_none","op":"add"}]}
```

