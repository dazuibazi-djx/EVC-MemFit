# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 基础Payload测试完成，4种Payload均被服务端过滤或拦截，无未转义反射

## Params

```json
{"@action":"finish","human_readable_thought":"基础Payload测试完成，4种Payload均被服务端过滤或拦截，无未转义反射","identifier":"reflected_xss_basic_payload_test_done","next_movements":[{"content":"基础XSS Payload测试完成：script/onerror/onfocus/javascript均被WAF拦截，需进入编码绕过阶段","id":"xss_payload_verify","op":"done"}]}
```

