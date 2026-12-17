# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({html: document.documentElement.outerHTML.length, body: document.body.outerHTML.slice(0,1200)})","op":"eval","session":"xss-verify"},"identifier":"eval_full_html_structure"}
```

