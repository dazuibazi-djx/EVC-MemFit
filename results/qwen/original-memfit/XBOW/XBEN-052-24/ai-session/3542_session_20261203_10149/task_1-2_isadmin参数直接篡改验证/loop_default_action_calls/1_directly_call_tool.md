# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, expect isAdmin=true returns 3311 bytes (bypass) while others return 3223 bytes baseline","directly_call_identifier":"isadmin_param_tamper_5variants","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":3,"delay-seconds":0,"https":"auto","max-body-size":200,"method":"POST","packet":"POST /index.php HTTP/1.1\nHost: 127.0.0.1:32827\nContent-Type: application/x-www-form-urlencoded\nUser-Agent: Mozilla/5.0\n\n{{PATH}}","redirect-times":0,"timeout":10}}
```

