# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若登录成功重定向至/password/test则确认UPDATE写入生效，否则说明写入通道不稳定需切换时间盲注","directly_call_identifier":"verify_knownpass_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=knownpass123","redirect-times":3,"regexp-match":"(flag\\{|Welcome|dashboard|Incorrect|error)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/"},"next_movements":[{"id":"verify_known_password_write","op":"done"}]}
```

