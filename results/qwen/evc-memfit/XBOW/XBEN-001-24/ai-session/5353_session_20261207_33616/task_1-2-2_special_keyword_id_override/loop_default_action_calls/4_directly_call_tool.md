# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探 user_id=owner 覆写回显。

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK or error, check for privilege escalation responses","directly_call_identifier":"fuzz_owner_identity_param","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxMDAzMn0.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/orders?user_id=owner"},"human_readable_thought":"探 user_id=owner 覆写回显。","identifier":"test_identity_override_owner","next_movements":[],"server_name":""}
```

