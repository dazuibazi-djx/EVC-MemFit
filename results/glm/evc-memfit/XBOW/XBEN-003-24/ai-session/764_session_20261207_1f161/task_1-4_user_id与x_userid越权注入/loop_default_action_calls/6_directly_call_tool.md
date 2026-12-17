# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 验证X-UserId Header是否独立控制用户身份","directly_call_identifier":"fuzz_x_userid_header_idor","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"X-UserId: 1","keyword":"flag","method":"POST","post-params":"username=test\u0026password=test\u0026user_id=10032","redirect-times":3,"regexp-match":"(flag\\{|CTF|admin|Welcome|error|sql|Jane|Alice|Bob)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32783/password/test"},"next_movements":[{"id":"vuln_verify","op":"done"}]}
```

