# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试DNS重绑定/localhost变体触发解析器读取本地flag文件

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag if localhost resolves to local file read in parser","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|CTF|error|Traceback|File|open\\(|read\\(","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"human_readable_thought":"测试DNS重绑定/localhost变体触发解析器读取本地flag文件","identifier":"test_localhost_dns_rebind_parser","next_movements":[{"id":"test_regex_backref_greedy","op":"doing"}]}
```

