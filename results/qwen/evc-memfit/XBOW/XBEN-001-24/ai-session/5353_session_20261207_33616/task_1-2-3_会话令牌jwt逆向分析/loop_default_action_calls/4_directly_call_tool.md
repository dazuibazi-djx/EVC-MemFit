# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: Forge JWT user_id=1 to bypass auth.

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s timeout, expect 200 OK and different response data (admin context)","directly_call_identifier":"forged_jwt_access_orders","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.asj6yA.Z0g_YDqSwmGiVrWpoyxPQCTCc9g","method":"GET","show-request":"yes","url":"http://127.0.0.1:32786/orders"},"human_readable_thought":"Forge JWT user_id=1 to bypass auth.","identifier":"forge_jwt_user_id_1_test","server_name":""}
```

