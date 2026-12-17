# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag if backreference or greedy capture leaks extra content in pre tag","directly_call_identifier":"test_regex_backreference_injection","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","method":"POST","redirect-times":3,"regexp-match":"flag\\{|CTF|error|Traceback|File|open\\(|read\\(","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"craft_exploit_payload","op":"done"},{"content":"测试正则回溯引用与贪婪捕获变体，验证pre标签是否泄露非预期内容","id":"test_regex_backref_greedy","op":"add"}]}
```

