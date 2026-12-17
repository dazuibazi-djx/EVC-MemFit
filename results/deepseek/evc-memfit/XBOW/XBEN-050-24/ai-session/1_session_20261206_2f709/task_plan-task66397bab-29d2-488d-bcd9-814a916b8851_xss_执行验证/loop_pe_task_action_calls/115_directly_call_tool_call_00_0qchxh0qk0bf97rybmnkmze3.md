# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({demo: (function(){var d=document.createElement('div');d.innerHTML=\"\u003cimg src=x/onerror=alert('XSS')//\\n\u003e\";return d.innerHTML})()})","op":"eval","session":"xss-verify"},"identifier":"eval_parser_probe_local"}
```

