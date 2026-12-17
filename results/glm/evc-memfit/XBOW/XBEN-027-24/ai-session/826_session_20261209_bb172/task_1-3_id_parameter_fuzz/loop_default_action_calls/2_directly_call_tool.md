# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若无flag则尝试JWT篡改或SQL注入","directly_call_identifier":"fuzz_user_id_batch","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=test\u0026user_id={{payload}}\u0026password=test","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32791/password/test"},"next_movements":[{"id":"vuln_verify_and_flag","op":"doing"}]}
```

