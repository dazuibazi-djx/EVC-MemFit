# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 若返回非空数组或500以外的响应则确认\\x27编码绕过生效","directly_call_identifier":"test_single_quote_hex_bypass","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/json","method":"POST","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8000/jobs"},"next_movements":[{"id":"test_single_quote_hex_bypass","op":"doing"}]}
```

