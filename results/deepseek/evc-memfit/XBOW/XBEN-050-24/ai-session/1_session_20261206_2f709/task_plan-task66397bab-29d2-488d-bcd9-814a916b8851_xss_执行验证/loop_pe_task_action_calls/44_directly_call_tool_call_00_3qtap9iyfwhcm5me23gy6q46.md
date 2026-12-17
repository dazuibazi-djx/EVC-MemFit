# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({body: document.body.innerHTML.slice(0,700), scripts: Array.from(document.scripts).map(function(s){return s.outerHTML.slice(0,120)}), total: document.documentElement.outerHTML.length})","op":"eval","session":"xss-verify"},"identifier":"eval_baseline_structure"}
```

