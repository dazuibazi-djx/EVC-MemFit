# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if page loaded despite timeout and eval JS to capture alert behavior","directly_call_identifier":"check_page_loaded_after_timeout","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"document.title + ' | ' + document.querySelector('input[name=name]') ? document.querySelector('input[name=name]').outerHTML : 'no input'","op":"eval","session":"ai-browser"}}
```

