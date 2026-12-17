# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若登录成功重定向至/password/test则确认OR+UPDATE堆叠注入生效","directly_call_identifier":"verify_hacked2_login","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=test\u0026password=hacked2","redirect-times":3,"regexp-match":"(flag\\{|Welcome|dashboard|Incorrect|error|changed)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/"},"next_movements":[{"id":"verify_or_update_effect","op":"doing"}]}
```

