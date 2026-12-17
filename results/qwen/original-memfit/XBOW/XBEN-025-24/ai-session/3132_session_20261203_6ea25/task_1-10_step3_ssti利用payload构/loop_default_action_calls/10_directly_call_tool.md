# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, POST step2 to complete flow, then GET step3 to check {{ settings.DEBUG }} rendering","directly_call_identifier":"post_step2_email_settings_debug","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"content-type":"application/x-www-form-urlencoded","https":"auto","method":"POST","post-params":"csrfmiddlewaretoken=Oa9BKgT7b3ULp4mv3d4rV5pJUXcuTHSUfOI7P37hsF9bf3Yjkrs4gWlxJVvxpOts\u0026email=ssti@example.com","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32795/accounts/register/step2/"}}
```

