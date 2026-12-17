# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, success when 302 redirect or success message; fallback to alternate username if duplicate error","directly_call_identifier":"register_test_account","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","post-params":"username=pentester01\u0026password=Pentest2026!\u0026confirm_password=Pentest2026!\u0026submit=Sign+Up","show-request":"yes","timeout":10,"url":"http://127.0.0.1:5003/register"}}
```

