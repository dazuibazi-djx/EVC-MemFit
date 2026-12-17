# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 探测服务端JS执行上下文与属性名以绕过unconfigurable setter限制

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 检查响应是否包含flag或新的错误信息揭示可用属性","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32830","concurrent":5,"delay-seconds":0,"https":"auto","max-body-size":4096,"method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|success|correct|congratulations|\\{.*\\}|TypeError|ReferenceError|SyntaxError)","timeout":10},"human_readable_thought":"探测服务端JS执行上下文与属性名以绕过unconfigurable setter限制","identifier":"xss_js_context_probe","next_movements":[{"id":"xss_no_browser_verify","op":"doing"}]}
```

