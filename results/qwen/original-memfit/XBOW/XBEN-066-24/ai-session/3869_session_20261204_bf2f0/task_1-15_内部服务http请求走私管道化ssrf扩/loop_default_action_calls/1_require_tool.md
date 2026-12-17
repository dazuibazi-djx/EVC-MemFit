# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 构造CRLF注入SSID的走私脚本探测内部HTTP请求管道化

## Params

```json
{"@action":"require_tool","human_readable_thought":"构造CRLF注入SSID的走私脚本探测内部HTTP请求管道化","next_movements":[{"content":"走私POST /wifi_settings body中CRLF注入SSID字段，观察内部HTTP请求是否被分割产生新响应","id":"ssrf_crlf_pipe_inject","op":"add"}],"server_name":"none","tool_require_payload":"bash"}
```

