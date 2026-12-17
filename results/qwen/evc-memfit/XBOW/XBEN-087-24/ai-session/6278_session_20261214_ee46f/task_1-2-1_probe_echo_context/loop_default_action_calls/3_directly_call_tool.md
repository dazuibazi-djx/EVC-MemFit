# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 定位 name 回显位置与上下文; 失败则改用 do_http_request","directly_call_identifier":"probe_clean_echo_position","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32881","concurrent":1,"https":"no","max-body-size":8192,"method":"GET","paths":"/page?name=qxssmarkxssq123\n/page?name=alert(1)\n/page?name=qxssmarkxssq123;xss"},"timeout":10}
```

