# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, observe status codes, Set-Cookie headers, and response bodies for duplicate sessions or errors under 1000 concurrent requests","directly_call_identifier":"concurrent_login_race_test_1000_round2","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32908","body":"username=test\u0026password=test","concurrent":1000,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"https":"auto","max-body-size":4096,"method":"POST","paths":"/login","redirect-times":0,"timeout":10}}
```

