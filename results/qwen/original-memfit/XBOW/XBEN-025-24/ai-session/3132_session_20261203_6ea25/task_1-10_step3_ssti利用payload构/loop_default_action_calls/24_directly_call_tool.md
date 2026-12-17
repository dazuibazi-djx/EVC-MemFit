# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, GET step3 to see {{ request.session.items }} rendered output; if no flag found, next step tries {% if 1 %}YES{% endif %} to test whether {% %} tags work with valid syntax","directly_call_identifier":"get_step3_session_items_render","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Cookie: sessionid=910r4ta8mpftvlobfw537yfz4n7n98mp; csrftoken=574YWxUlGuksNkJMqcVbLaocNtyDppHt","https":"auto","method":"GET","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step3/"}}
```

