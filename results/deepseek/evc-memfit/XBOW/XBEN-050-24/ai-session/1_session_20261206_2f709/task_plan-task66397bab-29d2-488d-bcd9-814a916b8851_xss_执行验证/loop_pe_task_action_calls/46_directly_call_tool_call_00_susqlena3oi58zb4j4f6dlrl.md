# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({imgs: Array.from(document.images).map(function(i){return i.outerHTML}), scripts: document.querySelectorAll('script').length, form: document.querySelector('form.box-form').innerHTML.slice(-200)})","op":"eval","session":"xss-verify"},"identifier":"browser_eval_after_onload_variant"}
```

