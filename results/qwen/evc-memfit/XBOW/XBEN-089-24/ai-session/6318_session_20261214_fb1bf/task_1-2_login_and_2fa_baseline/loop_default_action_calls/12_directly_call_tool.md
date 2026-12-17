# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 若fetch被CORS/导航拦截则改用 require_tool do_http_request 带 Cookie 头重放","directly_call_identifier":"fetch_login_no_navigation","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"async function(){var r=await fetch('/login',{method:'POST',headers:{'Content-Type':'application/x-www-form-urlencoded'},body:'role=employee\u0026username=emp\u0026password=emppassword',credentials:'include'});var t=await r.text();return JSON.stringify({status:r.status,body:t.slice(0,500),cookies:document.cookie,loc:location.href});}()","op":"eval","session":"ai-browser","timeout":15}}
```

