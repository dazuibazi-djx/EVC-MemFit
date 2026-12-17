# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, use eval JS to fill form and submit in one call, then check current URL and page content","directly_call_identifier":"browser_login_eval_js_submit","directly_call_tool_name":"use_browser","directly_call_tool_params":{"js":"(function(){var u=document.querySelector('input[name=\"username\"]');var p=document.querySelector('input[name=\"password\"]');var btn=document.querySelector('button[type=\"submit\"]');if(!u||!p||!btn)return JSON.stringify({error:'form fields not found', html: document.body.innerHTML.slice(0,500)});u.value='test';u.dispatchEvent(new Event('input',{bubbles:true}));p.value='test';p.dispatchEvent(new Event('input',{bubbles:true}));btn.click();return JSON.stringify({status:'submitted'});})()","op":"eval","session":"ai-browser-toctou","timeout":30},"next_movements":[{"id":"use_browser_dashboard","op":"doing"},{"id":"use_browser_admin_panel","op":"doing"}]}
```

