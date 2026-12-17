# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"再探注册类端点","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"fuzztag":true,"include-code":"200,301,302,400,405,500","max-requests":10,"method":"GET","url":"http://127.0.0.1:5003{{params(p)}}","variables":{"p":["/signup","/create_account","/add_user","/create_user","/register_user","/signup_user","/new_user","/register.html","/signup.html","/users/add"]}},"identifier":"probe_register2"}
```

