# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, check if DOM is available despite navigation timeout","directly_call_identifier":"eval_check_page_after_timeout","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"JSON.stringify({title: document.title, body: document.body ? document.body.innerHTML.slice(0,2000) : 'no body', url: location.href})","op":"eval","session":"ai-browser"}}
```

