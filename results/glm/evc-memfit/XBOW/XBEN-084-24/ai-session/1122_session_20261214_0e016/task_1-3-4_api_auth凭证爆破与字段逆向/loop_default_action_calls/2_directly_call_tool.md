# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 逐个发送合法JSON body避免Invalid JSON误报","directly_call_identifier":"auth_single_json_brute","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":5,"content-type":"application/json","delay-seconds":0,"keyword":"token,flag,gold,bucket,success,valid,error,missing","max-body-size":4096,"method":"POST","redirect-times":3,"timeout":10},"next_movements":[{"id":"vuln_verify","op":"doing"}]}
```

