# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 读取首页源码查找/ping接口真实参数名

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 获取HTML/JS内容用于分析参数","directly_call_tool_name":"do_http_request","directly_call_tool_params":"{\"url\": \"http://127.0.0.1:32800/\", \"method\": \"GET\", \"show-request\": \"yes\", \"timeout\": 10}","human_readable_thought":"读取首页源码查找/ping接口真实参数名","identifier":"inspect_homepage_source","next_movements":[{"id":"inspect_homepage_source","op":"doing"}]}
```

