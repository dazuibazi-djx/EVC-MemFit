# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 观察 file:///flag 是否被服务端读取；失败/被拒则继续测 file:///flag.txt","directly_call_identifier":"ssrf_file_flag","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","concurrent":1,"content-type":"application/x-www-form-urlencoded","delay-seconds":0,"https":"auto","max-body-size":2048,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10},"identifier":"ssrf_file_flag","next_movements":[{"id":"ssrf_file_flag","op":"doing"}]}
```

