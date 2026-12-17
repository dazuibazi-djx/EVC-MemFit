# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 分析已获取响应完成HTML注释、技术栈版本及PHP错误检测

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, timeout 10s","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","keyword":"\u003c!--","method":"GET","redirect-times":0,"regexp-match":"(?i)(flag|password|secret|notice|warning|fatal|stack trace|\u003c!--.*--\u003e)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32812/about.php"},"human_readable_thought":"分析已获取响应完成HTML注释、技术栈版本及PHP错误检测","identifier":"about_source_leak_analysis","next_movements":[{"id":"about_source_leak","op":"done"}]}
```

