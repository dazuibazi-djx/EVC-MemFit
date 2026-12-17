# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 通过Python3 urllib发送fetch payload并检查响应差异提取flag","directly_call_identifier":"python3_urllib_flag_exfil","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":15},"next_movements":[{"id":"firefox_headless_print_page","op":"done"},{"content":"使用Python3 urllib发送含fetch(/flag)的XSS payload URL，对比响应体差异提取flag；若静态响应无flag则尝试不同编码绕过","id":"python3_urllib_flag_exfil","op":"add"}]}
```

