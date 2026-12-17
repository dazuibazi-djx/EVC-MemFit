# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认hacked2密码是否有效以判断UPDATE写入能力","directly_call_identifier":"verify_hacked2_login_status","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=hacked2","redirect-times":0,"regexp-match":"(flag\\{|Welcome|dashboard|Incorrect|error|changed)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/"},"next_movements":[{"id":"extract_flag_via_update","op":"doing"}]}
```

