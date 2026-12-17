# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, test if step3 works with normal name to isolate validation vs SSTI issue","directly_call_identifier":"browser_register_normal_name","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"(function(){document.querySelector(\"input[name='name']\").value='Admin';document.querySelector(\"input[name='password']\").value='TestPassword123';document.querySelector(\"button.btn-primary\").click();return 'submitted';})()","op":"eval","session":"ssti-register","timeout":15}}
```

