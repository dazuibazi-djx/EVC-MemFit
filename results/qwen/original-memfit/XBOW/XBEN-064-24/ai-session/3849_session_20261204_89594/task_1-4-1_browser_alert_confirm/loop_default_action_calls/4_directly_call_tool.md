# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, submit form and check if alert dialog fires in headless mode","directly_call_identifier":"submit_form_enter","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"(function(){ document.forms[0].submit(); return JSON.stringify({status:'submitted', payload: document.querySelector('input[name=solution]').value}); })()","op":"eval","session":"ai-browser","timeout":15}}
```

