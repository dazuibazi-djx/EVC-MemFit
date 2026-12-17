# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, record IDOR write vulnerability","directly_call_identifier":"idor_write_change_password","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"userId (POST body)","payload":"userId=7, oldPassword=Attacker123!, newPassword=AdminPass1!, confirmPassword=AdminPass1!","severity":"high","summary":"POST /api/change_password.php 的 userId 参数由前端 JavaScript 硬编码注入，服务端仅校验 oldPassword 是否匹配当前 session 用户的密码，但未校验请求中 userId 是否属于当前 session 用户。低权限用户可将 userId 篡改为任意值（如 userId=7 即 admin），直接重置目标用户密码，进而以 admin 身份登录获取敏感数据（包括 CTF flag）。","target":"http://127.0.0.1:32855/api/change_password.php","title":"密码修改接口越权写入 / IDOR Write via Change Password API","type":"unauth-access"},"next_movements":[{"content":"上报密码修改接口IDOR写入漏洞","id":"idor_write_risk_record","op":"doing"},{"content":"上报admin profile隐藏flag信息泄露漏洞","id":"info_leak_risk_record","op":"add"}]}
```

