# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 成功返回 success:true 且新增记录含 uniqmark7391; 失败则改用其他可达基址","directly_call_identifier":"xss_marker_with_valid_url","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:5003","body":"url=http%3A%2F%2F127.0.0.1%3A5003%2F%3Funiqmark7391","concurrent":1,"content-type":"application/x-www-form-urlencoded","https":"auto","max-body-size":2048,"method":"POST","paths":"/add_url","redirect-times":3,"timeout":10},"next_movements":[{"id":"xss_marker","op":"doing"}]}
```

