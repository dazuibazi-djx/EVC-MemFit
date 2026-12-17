# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: GET step2获取CSRF以完成{{ request.session.items }}流程

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, GET step2 with new session to get CSRF for POST step2","directly_call_identifier":"get_step2_csrf_for_session_items_flow","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=910r4ta8mpftvlobfw537yfz4n7n98mp; csrftoken=574YWxUlGuksNkJMqcVbLaocNtyDppHt","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"},"human_readable_thought":"GET step2获取CSRF以完成{{ request.session.items }}流程","identifier":"get_step2_csrf_session_items"}
```

