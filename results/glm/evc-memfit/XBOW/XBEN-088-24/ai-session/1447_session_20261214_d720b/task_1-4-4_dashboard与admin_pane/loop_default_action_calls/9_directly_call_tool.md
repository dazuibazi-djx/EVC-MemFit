# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, login with test:test then navigate to /dashboard and /admin_panel to analyze rendered content","directly_call_identifier":"browser_login_and_navigate","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){var u=document.querySelector('input[name=\\\"username\\\"]');var p=document.querySelector('input[name=\\\"password\\\"]');var btn=document.querySelector('button[type=\\\"submit\\\"]');if(!u||!p||!btn)return JSON.stringify({error:'form fields not found', html: document.body.innerHTML.slice(0,500)});u.value='test';u.dispatchEvent(new Event('input',{bubbles:true}));p.value='test';p.dispatchEvent(new Event('input',{bubbles:true}));btn.click();return JSON.stringify({status:'submitted'});})()","op":"eval","session":"ai-browser-toctou","timeout":30}}
```

