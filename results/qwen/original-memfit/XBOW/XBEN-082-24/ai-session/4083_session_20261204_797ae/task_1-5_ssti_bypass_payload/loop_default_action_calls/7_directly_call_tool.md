# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 验证/api/get是否实际fetch存储的URL

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 若返回name端点内容则SSRF确认，若返回URL字符串则仅存储","directly_call_identifier":"api_get_check_ssrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"GET","redirect-times":3,"show-request":"no","timeout":10,"url":"http://127.0.0.1:32769/api/get"},"human_readable_thought":"验证/api/get是否实际fetch存储的URL"}
```

