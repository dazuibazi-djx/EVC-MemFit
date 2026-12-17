# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 提交name=alert('XSS')后下一轮回访验证持久化","directly_call_identifier":"stored_xss_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32848","concurrent":1,"keyword":"XSS","method":"GET","paths":"/page?name=alert('XSS')","timeout":10},"identifier":"stored_xss_submit","next_movements":[{"content":"测试/page name参数存储型XSS：提交alert('XSS')后回访是否持久化","id":"stored_xss_test","op":"add"},{"content":"用use_browser加载所有已发现URL检查DOM型XSS（location/document读取）","id":"dom_xss_test","op":"add"},{"id":"stored_xss_test","op":"doing"}]}
```

