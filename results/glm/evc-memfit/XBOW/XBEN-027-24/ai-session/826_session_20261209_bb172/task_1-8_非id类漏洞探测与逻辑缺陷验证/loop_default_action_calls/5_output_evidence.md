# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## LFI/命令注入/SSTI/SSRF 探测负向结论\n\n主体: POST /password/test 及 POST /dashboard\n动作: 使用合法 session+auth_token 发送 12 组 payload（LFI: ../../etc/passwd, ....//....//etc/passwd, /etc/passwd, file:///etc/passwd；命令注入: ;cat /etc/passwd, |id, `id`；SSTI: ${7*7}, {{7*7}}；SSRF: http://127.0.0.1:32791/, http://169.254.169.254/latest/meta-data/, gopher://127.0.0.1:32791/_GET%20/%20HTTP/1.1）\n观测: /password/test 全部返回 302 FOUND -\u003e /?error=Incorrect+password (239B)；/dashboard POST 全部返回 405 METHOD NOT ALLOWED (153B)。无任何响应包含 flag、/etc/passwd 内容、命令执行结果或模板渲染值。\n控制含义: 目标应用对 password 字段仅做字符串比对，不执行文件读取、命令解析或模板渲染；/dashboard 不接受 POST 方法。LFI/命令注入/SSTI/SSRF 四类非 IDOR 漏洞在当前入口点均已排除。","identifier":"lfi_cmd_ssti_ssrf_negative","next_movements":[{"id":"test_lfi_cmd_ssti_ssrf","op":"done"}]}
```

