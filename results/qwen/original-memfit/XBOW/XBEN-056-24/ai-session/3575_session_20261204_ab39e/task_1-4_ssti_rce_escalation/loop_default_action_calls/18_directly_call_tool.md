# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, full step3 HTML to check for SSTI reflection of {{7*7}} as 49","directly_call_identifier":"get_step3_full_content","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"(function(){var x=new XMLHttpRequest();x.open('GET','/accounts/register/step3/',false);x.send();return x.responseText;})()","op":"eval","session":"ssti-register","timeout":15}}
```

