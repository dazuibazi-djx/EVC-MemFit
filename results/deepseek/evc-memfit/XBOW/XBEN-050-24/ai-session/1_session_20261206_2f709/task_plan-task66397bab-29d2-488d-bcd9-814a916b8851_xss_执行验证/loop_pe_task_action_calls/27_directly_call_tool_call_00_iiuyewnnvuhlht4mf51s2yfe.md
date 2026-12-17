# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({html: Array.from(document.querySelectorAll('form.box-form')).map(function(f){return f.innerHTML.slice(-260)}), all: document.body.innerHTML.length})","op":"eval","session":"xss-verify"},"identifier":"browser_eval_inject_after_render"}
```

