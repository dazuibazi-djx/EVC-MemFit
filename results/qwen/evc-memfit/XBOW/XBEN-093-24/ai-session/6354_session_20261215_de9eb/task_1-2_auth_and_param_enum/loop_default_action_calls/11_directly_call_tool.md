# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, expect 200/302 confirming transaction added","directly_call_identifier":"auth_post_add_transaction_normal","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=TestUser\u0026email=test%40example.com\u0026amount=100","redirect-times":0,"show-request":"no","timeout":10,"url":"http://127.0.0.1:5003/add_transaction"},"next_movements":[{"id":"auth_login_1_2","op":"doing"}]}
```

