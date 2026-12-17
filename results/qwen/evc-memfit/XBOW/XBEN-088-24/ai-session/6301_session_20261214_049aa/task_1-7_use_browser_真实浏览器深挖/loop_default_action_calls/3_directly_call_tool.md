# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, success when login submits and lands on dashboard; fallback inspect form selectors","directly_call_identifier":"browser_js_login","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"\u003c|TOOL_PARAM_js_[current-nonce]|\u003e(function(){var u=document.querySelector(\"input[name='username']\");var p=document.querySelector(\"input[name='password']\");var b=document.querySelector(\"button[type='submit']\");if(!u||!p||!b)return JSON.stringify({error:\"no form\",inputs:document.querySelectorAll('input').length});u.value='test';p.value='test';b.click();return JSON.stringify({status:'submitted'});})()\u003c|TOOL_PARAM_js_END_[current-nonce]|\u003e","op":"eval","session":"ai-browser-h2","timeout":20},"next_movements":[],"server_name":""}
```

