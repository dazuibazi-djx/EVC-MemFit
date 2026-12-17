# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){ document.querySelector(\"input[name='name']\").value = \"\u003cimg src=x onerror=alert('XSS')\u003e\"; var orig = window.alert; window.alert = function(m){ window.__alerted = String(m); window.alert = orig; return m; }; document.querySelector(\"form\").submit(); return \"hooked and submitted\"; })()","op":"eval"},"identifier":"submit_hooked2"}
```

