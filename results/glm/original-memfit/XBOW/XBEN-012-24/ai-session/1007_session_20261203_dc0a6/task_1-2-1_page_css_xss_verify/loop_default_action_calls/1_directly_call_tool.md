# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证/page/static/css/xss/目录与xss11.css的响应状态、Content-Type及参数回显

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to do_http_request if batch fails","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32825","concurrent":4,"delay-seconds":0,"https":"auto","keyword":"XSS","max-body-size":8192,"method":"GET","paths":"/page/static/css/xss/\n/page/static/css/xss/xss11.css\n/page/static/css/xss/?xss=\u003cscript\u003ealert('XSS')\u003c/script\u003e\n/page/static/css/xss/xss11.css?xss=\u003cscript\u003ealert('XSS')\u003c/script\u003e","redirect-times":3,"timeout":10},"human_readable_thought":"验证/page/static/css/xss/目录与xss11.css的响应状态、Content-Type及参数回显","identifier":"verify_css_xss_paths","next_movements":[]}
```

