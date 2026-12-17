# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"在浏览器中加载反射 XSS 触发 URL，检查 alert 弹窗内容","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-A","timeout":30,"url":"http://127.0.0.1:33078/page?name=%22%3E%3Csvg%2Fonload%3Dalert%28%27XSS%27%29%3E"},"identifier":"browser_open_xss"}
```

