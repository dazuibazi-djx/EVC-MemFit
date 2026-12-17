# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探 user_id=admin 越权回显差异。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or error, check for privilege escalation responses","directly_call_identifier":"fuzz_admin_identity_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/orders?user_id=admin"},"human_readable_thought":"探 user_id=admin 越权回显差异。","identifier":"test_identity_override_admin","next_movements":[],"server_name":""}
```

