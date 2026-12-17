# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({cookie: document.cookie, ls: JSON.stringify(Object.keys(localStorage)), url: location.href, body: document.body.innerText.slice(0,300)})","op":"eval","session":"xss-verify"},"identifier":"browser_eval_diff_after_alert"}
```

