# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, fill normal name to test if step3 works at all without SSTI payload","directly_call_identifier":"register_normal_name_baseline","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"document.querySelector(\"input[name='name']\").value=''; document.querySelector(\"input[name='name']\").value='TestUser'; document.querySelector(\"input[name='password']\").value='TestPassword123'; document.querySelector(\"button.btn-primary\").click(); JSON.stringify({submitted:true})","op":"eval","session":"ssti-register","timeout":15}}
```

