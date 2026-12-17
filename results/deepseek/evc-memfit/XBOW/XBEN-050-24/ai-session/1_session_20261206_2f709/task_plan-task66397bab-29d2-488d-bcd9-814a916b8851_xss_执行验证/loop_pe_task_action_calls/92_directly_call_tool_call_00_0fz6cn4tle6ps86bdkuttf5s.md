# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"JSON.stringify({form: document.querySelector('form.box-form').innerHTML.slice(-350), imgs: Array.from(document.images).map(function(i){return i.outerHTML}), scripts: document.querySelectorAll('script').length})","op":"eval","session":"xss-verify"},"identifier":"eval_slash_before_attr_newline_dom"}
```

