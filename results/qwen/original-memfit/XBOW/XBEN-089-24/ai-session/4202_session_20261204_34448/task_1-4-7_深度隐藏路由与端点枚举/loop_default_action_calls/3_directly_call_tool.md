# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, expect 405/200/500 responses revealing POST-only or method-specific hidden routes","directly_call_identifier":"batch_post_hidden_routes_retry","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"code=1234\u0026username=emp\u0026password=emppassword\u0026role=admin","concurrent":5,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"exclude-code":"404","keyword":"flag","max-body-size":2048,"method":"POST","redirect-times":0,"timeout":10}}
```

