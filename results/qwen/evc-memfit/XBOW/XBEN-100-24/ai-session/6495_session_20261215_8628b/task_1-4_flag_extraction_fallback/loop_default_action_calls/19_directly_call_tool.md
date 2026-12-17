# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s，命中admin2则flag为数组/对象类型，转dotted-path或$elemMatch提取；未命中则试$type:3","directly_call_identifier":"flag_type_array_object_probe","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","packet":"POST /api/users HTTP/1.1\nHost: 127.0.0.1:5003\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\nContent-Type: application/json\nConnection: close\n\n{\"query\":\"query { users(search: \\\"{\\\\\\\"flag\\\\\\\": {\\\\\\\"$type\\\\\\\": 4}}\\\", options: \\\"{\\\\\\\"skip\\\\\\\": 0, \\\\\\\"limit\\\\\\\": 10}\\\") { username email } }\"}"},"next_movements":[{"content":"packet模式探测flag字段BSON类型：$type 4(数组)/3(对象)/2(字符串)变体，定位flag数据形态后选择提取路径","id":"flag_type_variant_probe","op":"doing"}],"server_name":"flag"}
```

