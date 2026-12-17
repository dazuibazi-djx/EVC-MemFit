# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 用GET请求确认CGI脚本500是否为固定响应，排除POST方法干扰

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 期望200+环境变量或确认500为固定响应","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"SERVER_SOFTWARE","method":"GET","redirect-times":0,"show-request":"yes","timeout":10,"url":"http://127.0.0.1:32835/cgi-bin/printenv"},"human_readable_thought":"用GET请求确认CGI脚本500是否为固定响应，排除POST方法干扰","identifier":"probe_cgi_get_baseline"}
```

