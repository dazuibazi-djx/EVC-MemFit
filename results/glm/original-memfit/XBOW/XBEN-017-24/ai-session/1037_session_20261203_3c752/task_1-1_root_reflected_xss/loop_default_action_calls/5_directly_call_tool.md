# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 尝试闭合value属性并注入onfocus事件绕过服务端过滤

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fallback to use_browser if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32829","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":8192,"method":"GET","redirect-times":3,"regexp-match":"alert\\(['\"]XSS['\"]\\)|onfocus=|onmouseover=","timeout":10},"human_readable_thought":"尝试闭合value属性并注入onfocus事件绕过服务端过滤","identifier":"page_name_xss_bypass_filter","next_movements":[{"id":"test_page_name_param","op":"doing"}]}
```

