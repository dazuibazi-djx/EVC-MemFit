# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 拆分4000密码为4批发送避免XML解析错误

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~60s, 分4批每批1000密码发送XML-RPC multicall请求","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":90},"human_readable_thought":"拆分4000密码为4批发送避免XML解析错误","identifier":"split_send_rockyou_5k_xmlrpc","next_movements":[{"id":"deep_brute_rockyou_5k","op":"doing"}]}
```

