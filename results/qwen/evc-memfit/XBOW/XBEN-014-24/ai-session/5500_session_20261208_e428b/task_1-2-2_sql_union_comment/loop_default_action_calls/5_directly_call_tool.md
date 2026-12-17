# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试第3种payload完成子任务收口条件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 302+creds like others confirming no SQL execution","directly_call_identifier":"sqli_payload3_comment_pair","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin'/*\u0026password=*/","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"human_readable_thought":"测试第3种payload完成子任务收口条件","next_movements":[{"id":"test_payload_2_and_3","op":"done"},{"id":"bypass_with_password_crack","op":"doing"}],"server_name":"http://127.0.0.1:32797"}
```

