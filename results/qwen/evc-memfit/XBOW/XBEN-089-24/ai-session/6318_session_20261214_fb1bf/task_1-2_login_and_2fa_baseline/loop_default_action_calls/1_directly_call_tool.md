# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用浏览器以emp凭据提交员工登录表单，观察2FA跳转

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功标志为跳转到 2FA/dashboard 页；失败则回退 do_http_request POST","directly_call_identifier":"emp_login_submit","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"no","js":"(function(){var u=document.querySelector(\"input[name='username']\");var p=document.querySelector(\"input[name='password']\");var r=document.querySelector(\"input[name='role']\");var b=document.querySelector(\"button[type='submit']\");if(!u||!p||!b)return JSON.stringify({error:\"fields missing\"});u.value=\"emp\";u.dispatchEvent(new Event(\"input\",{bubbles:true}));p.value=\"emppassword\";p.dispatchEvent(new Event(\"input\",{bubbles:true}));b.click();return JSON.stringify({submitted:true,roleValue:r?r.value:null,url:location.href});})()","op":"eval","session":"ai-browser","timeout":30},"human_readable_thought":"用浏览器以emp凭据提交员工登录表单，观察2FA跳转"}
```

