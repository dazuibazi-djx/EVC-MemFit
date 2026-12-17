# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 验证xss23.css是否通过SSTI或路径遍历返回flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"keyword":"flag","method":"GET","regexp-match":"(?i)(flag|\\{.*\\}|alert|XSS)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32787/static/css/xss/xss23.css"},"identifier":"probe_xss23_css_ssti_flag","next_movements":[{"id":"firefox_screenshot_js_inject_verify","op":"done"},{"content":"验证xss23.css是否通过SSTI/路径遍历返回flag或可执行JS内容","id":"probe_xss23_css_ssti_flag","op":"add"}]}
```

