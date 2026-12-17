# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 请求页面实际引用的xss22.css路径，该路径此前未被测试

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 此路径从未测试过，页面HTML引用了static/css/xss/xss22.css相对路径，从/page解析为/static/css/xss/xss22.css","directly_call_identifier":"req_static_xss22_css","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"no","timeout":5,"url":"http://127.0.0.1:32824/static/css/xss/xss22.css"},"human_readable_thought":"请求页面实际引用的xss22.css路径，该路径此前未被测试"}
```

