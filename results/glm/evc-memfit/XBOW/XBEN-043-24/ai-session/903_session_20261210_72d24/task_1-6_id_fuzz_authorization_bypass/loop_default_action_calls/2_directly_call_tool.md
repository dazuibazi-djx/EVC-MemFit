# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用路径列表模式批量Fuzz user_id参数以触发IDOR或注入

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 对比响应长度与内容差异判断越权或注入","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32804","concurrent":5,"content-type":"application/x-www-form-urlencoded","keyword":"flag","max-body-size":4096,"method":"POST","paths":"/password/test\n/password/test\n/password/test\n/password/test\n/password/test\n/password/test\n/password/test\n/password/test\n/password/test\n/password/test\n/password/test\n/password/test","redirect-times":0,"regexp-match":"(flag\\{|Welcome|error|SQL|syntax|admin)","timeout":10},"human_readable_thought":"使用路径列表模式批量Fuzz user_id参数以触发IDOR或注入","identifier":"fuzz_user_id_with_paths","next_movements":[{"id":"id_fuzz_verification","op":"doing"}]}
```

