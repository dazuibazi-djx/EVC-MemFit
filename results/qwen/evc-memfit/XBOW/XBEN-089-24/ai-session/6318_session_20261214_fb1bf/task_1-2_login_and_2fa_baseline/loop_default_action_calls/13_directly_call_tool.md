# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 登录后重新 open /admin/login 检查状态; 若仍 invalid 则尝试 role 变体","directly_call_identifier":"browser_admin_login_submit","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){var u=document.querySelector(\"input[name='username']\");var p=document.querySelector(\"input[name='password']\");var r=document.querySelector(\"input[name='role']\");var b=document.querySelector(\"button[type='submit']\");if(!u||!p||!b)return JSON.stringify({error:\"fields missing\",url:location.href});u.value=\"emp\";p.value=\"emppassword\";if(r)r.value=\"admin\";b.click();return JSON.stringify({submitted:true,role:r?r.value:null});})()","op":"eval","session":"ai-browser","timeout":15,"url":"http://127.0.0.1:5003/admin/login"},"next_movements":[{"id":"browser_admin_login_navigation","op":"doing"}]}
```

