# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, if response shows value=\"49\" instead of value=\"{{7*7}}\" then SSTI via Jinja2 confirmed on login page","directly_call_identifier":"post_login_ssti_username_test","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","headers":"Cookie: csrftoken=NbBO5Cndktip8J5VBPvDJDJBxyqucA3K","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=1zs2gz8mhWsOenayRQDN7G8H5lIfheEDEATGb1lprfA3cW5jivYgG9H8sJYzjExd\u0026username={{7*7}}\u0026password=test","redirect-times":0,"timeout":10,"url":"http://127.0.0.1:32795/accounts/login/"}}
```

