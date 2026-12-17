# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用单JSON body逐个测试认证端点字段差异

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 发送合法JSON探测认证逻辑","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","body":"{\"username\":\"admin\",\"password\":\"admin\"}","concurrent":1,"content-type":"application/json","delay-seconds":0.2,"keyword":"flag,gold,bucket,token,secret,key,admin,user,error,valid,success,missing","max-body-size":4096,"method":"POST","paths":"/api/auth","timeout":10},"human_readable_thought":"使用单JSON body逐个测试认证端点字段差异","identifier":"probe_auth_single_json","next_movements":[{"id":"probe_auth_endpoint","op":"doing"}]}
```

