# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## password字段模糊测试否定结果\n\n主体: POST /password/test 表单 password 字段\n动作: 批量发送18组payload(空值/test/admin/password/123456/SQL注入/SSTI/路径遍历/null/undefined/flag等)\n观测: 所有请求均返回302重定向，响应体239字节一致，Location头指向/?error=Invalid+password，无flag/error差异/信息泄露\n控制含义: password字段在当前测试范围内不存在注入、SSTI、遍历或信息泄露漏洞，该子任务验证完成(否定结果)","identifier":"password_fuzz_negative_result","next_movements":[{"id":"password_fuzz_exec","op":"done"}]}
```

