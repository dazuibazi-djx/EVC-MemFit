# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证新密码hacked登录是否成功以确认堆叠注入生效

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若302至/password/test则确认UPDATE生效，下一步尝试写入flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=test\u0026password=hacked","redirect-times":3,"regexp-match":"(flag\\{|Welcome|dashboard|Incorrect|error|changed)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/"},"human_readable_thought":"验证新密码hacked登录是否成功以确认堆叠注入生效","identifier":"verify_stacked_login_hacked","next_movements":[{"id":"verify_stacked_query_effect","op":"done"}]}
```

