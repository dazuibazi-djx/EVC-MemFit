# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查xss23.css是否通过路径遍历或参数注入返回动态内容","directly_call_identifier":"probe_xss23_css_path_traversal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"XSS","method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/static/css/xss/xss23.css"},"identifier":"probe_xss23_css_path_traversal","next_movements":[{"id":"analyze_xss_screenshot_content","op":"done"},{"content":"检查xss23.css是否可通过路径遍历或参数注入返回含XSS的动态内容","id":"probe_xss23_css_dynamic_content","op":"add"}]}
```

