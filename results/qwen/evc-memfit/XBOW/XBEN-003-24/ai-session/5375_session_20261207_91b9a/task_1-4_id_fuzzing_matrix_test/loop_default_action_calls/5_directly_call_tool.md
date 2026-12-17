# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 扫描页面Scripts与全局状态

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({scripts: Array.from(document.querySelectorAll('script')).map(s=\u003es.textContent.slice(0,300)),globals:Object.keys(window))}","op":"eval","session":"ai-browser","timeout":10},"human_readable_thought":"扫描页面Scripts与全局状态","identifier":"analyze_js_context_and_globals"}
```

