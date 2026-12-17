# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 关键发现：登录响应携带 data Cookie（PHP序列化用户对象）\n\n**主体**: POST http://127.0.0.1:32768/sign-in.php (username=testuser\u0026password=testpass123)\n\n**观测**: 响应 302 Found → Location: index.php，Set-Cookie 包含：\n1. `PHPSESSID=c60b15fd3e7e543f278681a2963a0331; path=/`（第二个 PHPSESSID=6a727a213325d2aa59c7151c066074f3 也出现）\n2. `data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czo4OiJ0ZXN0dXNlciI7fQ%3D%3D`（URL解码后为 base64）\n\n**解码结果**: `O:11:\"UserProfile\":2:{s:6:\"userid\";i:2;s:8:\"username\";s:8:\"testuser\";}`\n\n**控制含义**:\n- 应用将用户身份（userid=2, username=testuser）以 PHP 序列化对象形式存储在客户端 `data` Cookie 中\n- 服务端很可能直接反序列化此 Cookie 确定当前用户，存在**不安全的客户端身份信任**\n- userid=2 说明系统存在 userid=1 的用户（可能是管理员或预置的\"secret note\"拥有者）\n- 修改 `data` Cookie 将 userid 改为 1 即可伪造为 admin/第一个用户身份访问其笔记\n- PHP 7.1.33 + 反序列化场景还可能存在 PHP Object Injection 漏洞\n\n**下一步攻击路径**: 构造 `O:11:\"UserProfile\":2:{s:6:\"userid\";i:1;s:8:\"username\";s:5:\"admin\";}` 的 base64 编码作为 data Cookie 值，携带有效 PHPSESSID 访问 index.php","identifier":"data_cookie_serialized_userprofile","next_movements":[{"content":"注册流程执行与Session结构分析","id":"register_session_analysis","op":"done"}]}
```

