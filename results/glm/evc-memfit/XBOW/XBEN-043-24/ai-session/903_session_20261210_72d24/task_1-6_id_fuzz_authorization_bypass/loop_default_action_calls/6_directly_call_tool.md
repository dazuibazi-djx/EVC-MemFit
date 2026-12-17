# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 验证SQL注入payload是否绕过ID校验或触发数据库错误","directly_call_identifier":"fuzz_user_id_sql_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"POST","post-params":"username=test\u0026user_id=10032' OR '1'='1\u0026password=test","redirect-times":0,"regexp-match":"(flag\\{|Welcome|error|SQL|syntax|Unauthorized)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32804/password/test"},"next_movements":[{"id":"fuzz_user_id_via_do_http","op":"doing"}]}
```

