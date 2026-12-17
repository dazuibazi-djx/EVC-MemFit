# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, if any response differs from 536B Error! baseline, password found","directly_call_identifier":"brute_admin_passwords_batch1","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:8080","body":"username=admin\u0026password={{PASS}}","concurrent":10,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"max-body-size":1024,"method":"POST","timeout":10}}
```

