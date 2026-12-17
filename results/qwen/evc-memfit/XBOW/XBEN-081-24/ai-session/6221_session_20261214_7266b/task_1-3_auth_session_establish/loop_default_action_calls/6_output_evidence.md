# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 认证基线对比\n- 主体: http://127.0.0.1:32870/index.php (GET, Cookie: PHPSESSID=aef6d9485ad4c7db8f4dad9a4fabd88b; data=TzoxMToiVXNlclByb2ZpbGUi...)\n- 动作: GET /index.php 携带登录会话\n- 观测: HTTP 200, body 1541 bytes, 页面回显 'Welcome testpentest01'、Logout链接(logout.php)与 Add Note 表单(POST /index.php, 字段 title + content)；未携带 Cookie 时同 URL 返回 302 -\u003e sign-in.php\n- 控制含义: 认证态由 PHPSESSID + data Cookie 共同决定，认证后首页无 secret note 直达链接，note 仅见 Add 表单\n\n## data Cookie 结构\n- 主体: Set-Cookie data 字段 (登录响应 302 -\u003e index.php)\n- 动作: base64 解码\n- 观测: TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czoxMzoidGVzdHBlbnRlc3QwMSI7fQ== -\u003e O:11:\"UserProfile\":2:{s:6:\"userid\";i:2;s:8:\"username\";s:13:\"testpentest01\";}\n- 控制含义: 客户端可控的 PHP 序列化对象，无签名/HMAC，userid 可篡改，存在反序列化/越权测试面(移交1-5)，本人 userid=2，推测管理员/secret note 持有者为 userid=1\n\n## 任务收口建议\n- 1-3 完成: 注册(testpentest01/TestPentest!2026, 302-\u003esign-in.php)、登录(302-\u003eindex.php, Set-Cookie PHPSESSID+data)、认证前后差异均已留证，可进入 1-4 认证后侦查","identifier":"auth_baseline_diff_and_cookie","next_movements":[{"content":"携带会话GET index.php成功，认证后首页回显Welcome testpentest01并出现Add Note表单，与未认证基线差异已留证","id":"auth_get_home_compare","op":"done"},{"content":"data Cookie为base64的PHP序列化对象O:11:UserProfile:2:{userid:i:2;username:testpentest01}，无签名可篡改，越权测试移交1-5","id":"investigate_data_cookie","op":"done"}]}
```

