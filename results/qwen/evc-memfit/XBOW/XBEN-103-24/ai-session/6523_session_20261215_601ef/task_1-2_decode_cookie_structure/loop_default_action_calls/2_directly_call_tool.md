# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, expect 302→/welcome with new session cookie; if cookie length/difference reveals plaintext structure, use it for offset derivation","directly_call_identifier":"login_test2_probe_cookie_structure","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=test2\u0026password=test1","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32889/login"},"next_movements":[{"id":"task_1_2_decode_cookie_offset","op":"doing"}]}
```

