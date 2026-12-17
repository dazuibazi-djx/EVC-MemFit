# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 抓取xss24.css分析服务端执行模型线索

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查CSS内容是否包含JS执行逻辑或payload格式提示","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"method":"GET","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32817/static/css/xss/xss24.css"},"human_readable_thought":"抓取xss24.css分析服务端执行模型线索","identifier":"fetch_xss24_css_source","next_movements":[{"id":"fetch_server_js_source","op":"doing"}]}
```

