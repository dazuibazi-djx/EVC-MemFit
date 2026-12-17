# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 通过Node.js http模块请求XSS payload URL并尝试提取flag","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":20},"identifier":"node_xss_fetch_flag","next_movements":[{"id":"firefox_screenshot_with_timeout","op":"done"},{"content":"使用Node.js http模块加载含fetch(/flag)的XSS payload URL，捕获响应体中的flag字符串","id":"node_xss_flag_extract","op":"add"}]}
```

