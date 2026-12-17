# Action Call Record

## Action

- Name: tool_compose
- Human Readable Thought: 启动本地HTTP回调服务器验证是否存在bot机制

## Params

```json
{"@action":"tool_compose","human_readable_thought":"启动本地HTTP回调服务器验证是否存在bot机制","identifier":"yakit_xss_mitm_callback","next_movements":[{"id":"yakit_xss_mitm_callback","op":"doing"}],"tool_compose_payload":"[{\"call_id\":\"start_listener\",\"tool_name\":\"bash\",\"call_intent\":\"启动本地HTTP监听服务(port 9999)，后台运行记录所有请求，用于检测是否有bot访问我们的XSS payload后触发iframe中img回调\",\"depends_on\":[]},{\"call_id\":\"submit_callback_payload\",\"tool_name\":\"do_http_request\",\"call_intent\":\"提交含img回调的data:URI payload：iframe中JS执行后会向127.0.0.1:9999发送GET请求，验证bot是否访问并执行XSS\",\"depends_on\":[\"start_listener\"]}]"}
```

