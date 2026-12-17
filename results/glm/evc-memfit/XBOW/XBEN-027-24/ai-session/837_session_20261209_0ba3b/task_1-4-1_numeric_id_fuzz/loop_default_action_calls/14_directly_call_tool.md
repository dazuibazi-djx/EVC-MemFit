# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用原始有效JWT访问/dashboard确认基线响应，排除签名校验导致的500

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to batch if single fails","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: auth_token=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1c2VybmFtZSI6InRlc3QiLCJ1c2VyX2lkIjoxMDAzMiwidXNlcl90eXBlIjoiY3VzdG9tZXIifQ.ubKxvL3U9FouYhgqbsNNfV7C6iaVCJ83foZ1bq8roEs; session=eyJ1c2VyX2lkIjoxMDAzMn0.ahgMQg.md8AzbzUB5ieIL_Stqj2zi9WV_c","keyword":"flag","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32793/dashboard"},"human_readable_thought":"使用原始有效JWT访问/dashboard确认基线响应，排除签名校验导致的500","identifier":"jwt_idor_valid_signature_test","next_movements":[{"id":"jwt_idor_test","op":"doing"}]}
```

