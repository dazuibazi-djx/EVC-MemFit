# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 测试contact.php的email字段是否触发URL请求

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, check if URL in email field triggers different response or outbound request","directly_call_identifier":"contact_ssti_url_email_ssrf","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"auto","method":"POST","post-params":"name=test\u0026email=http://169.254.169.254/latest/meta-data/\u0026message=http://127.0.0.1:6379","redirect-times":0,"show-request":"no","timeout":15,"url":"http://127.0.0.1:32780/contact.php"},"human_readable_thought":"测试contact.php的email字段是否触发URL请求"}
```

