# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 批量枚举已确认ID=1为admin草稿越权可读，补无Cookie负向对照

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 预期无Cookie GET /edit_draft/1 返回302重定向；若200则该草稿为公开资源需重新评估IDOR结论","directly_call_identifier":"idor_noauth_control","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/edit_draft/1"},"human_readable_thought":"批量枚举已确认ID=1为admin草稿越权可读，补无Cookie负向对照","identifier":"idor_noauth_control","next_movements":[{"id":"idor_batch_enum_ids","op":"done"},{"id":"idor_noauth_control","op":"doing"}],"server_name":""}
```

