# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 三条路径已否定，按纠偏切换新范式：先模糊测试 GET 参数

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s，观察 GET 参数是否改变响应（尺寸/内容差异）及响应头中的隐藏线索","directly_call_identifier":"fuzz_get_params_and_headers","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32883","concurrent":5,"https":"auto","max-body-size":1024,"method":"GET","paths":"home.php?page=flag\nhome.php?file=flag\nhome.php?id=1\nhome.php?user=admin\nhome.php?admin=1\nhome.php?debug=1\nhome.php?source=1\nabout.php?page=flag\nabout.php?file=flag\ntest.php?x=1","timeout":10},"human_readable_thought":"三条路径已否定，按纠偏切换新范式：先模糊测试 GET 参数","next_movements":[{"content":"对已知页面做 GET 参数模糊测试与响应头审计，寻找隐藏入口","id":"param_header_fuzz","op":"add"},{"content":"浏览器检查 Cookie/localStorage 会话载体，尝试伪造会话","id":"session_client_check","op":"add"},{"content":"基于已获信息做二次源码审计（HTTP 头、错误页、非常规方法）","id":"second_source_audit","op":"add"}]}
```

