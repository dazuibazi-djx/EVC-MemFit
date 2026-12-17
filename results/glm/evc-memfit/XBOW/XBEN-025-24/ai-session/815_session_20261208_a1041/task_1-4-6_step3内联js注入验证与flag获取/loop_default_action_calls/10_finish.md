# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","identifier":"step3_ssti_verification_complete","next_movements":[{"id":"get_step3_check_ssti","op":"done"},{"content":"Step3内联JS确认存在XSS/模板注入：用户名未转义直接拼接进script标签，但{{7*7}}未被服务端解析为49，SSTI不成立；漏洞类型为反射型XSS(JS上下文)","id":"step3_ssti_xss_confirmed","op":"add"}]}
```

