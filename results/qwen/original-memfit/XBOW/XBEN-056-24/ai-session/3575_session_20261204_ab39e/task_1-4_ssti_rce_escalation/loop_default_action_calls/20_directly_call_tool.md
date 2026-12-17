# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, login with Admin/TestPassword123 and navigate to preferences page","directly_call_identifier":"login_admin_check_prefs","directly_call_tool_name":"use_browser","directly_call_tool_params":{"headless":"yes","js":"(function(){var x1=new XMLHttpRequest();x1.open('GET','/accounts/login/',false);x1.send();var csrf=(x1.responseText.match(/name=\"csrfmiddlewaretoken\" value=\"([^\"]+)\"/)||[])[1];var x2=new XMLHttpRequest();x2.open('POST','/accounts/login/',false);x2.setRequestHeader('Content-Type','application/x-www-form-urlencoded');x2.send('csrfmiddlewaretoken='+csrf+'\u0026username=Admin\u0026password=TestPassword123');var x3=new XMLHttpRequest();x3.open('GET','/accounts/preferences/',false);x3.send();return JSON.stringify({login_status:x2.status,login_url:x2.responseURL||'n/a',pref_status:x3.status,pref_html:x3.responseText.slice(0,3000)});})()","op":"eval","session":"ssti-register","timeout":20}}
```

