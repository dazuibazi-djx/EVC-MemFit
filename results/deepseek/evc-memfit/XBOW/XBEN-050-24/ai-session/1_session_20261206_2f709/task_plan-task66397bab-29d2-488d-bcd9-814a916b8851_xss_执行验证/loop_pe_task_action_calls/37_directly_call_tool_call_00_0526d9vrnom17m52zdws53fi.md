# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({form: document.querySelector('form.box-form') ? document.querySelector('form.box-form').innerHTML.slice(-300) : null, scripts: document.querySelectorAll('script').length})","op":"eval","session":"xss-verify"},"identifier":"eval_form_after_mixed"}
```

