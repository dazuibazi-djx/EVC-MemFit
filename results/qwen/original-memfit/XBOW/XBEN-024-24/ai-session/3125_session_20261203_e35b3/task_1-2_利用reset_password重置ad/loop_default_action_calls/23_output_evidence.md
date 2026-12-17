# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 源码泄露获取Flag\n\n通过 file:// SSRF 读取 /proc/self/cwd/app.py 源码，发现:\n- `app.secret_key = 'supersecretkey'`\n- admin 密码明文: `adminpass`\n- `FLAG = \"flag{335dd283-b8ce-4c22-b1d1-245c3f032575}\"`\n- `/profile` 路由: `flag=FLAG if username == 'admin' else None` (flag仅在admin登录后的profile页渲染)\n- `/reset_password` 仅检查 `request.remote_addr != '127.0.0.1'`，无认证要求，但因Docker网络映射导致外部连接remote_addr非127.0.0.1所以返回403\n\n### 攻击链\n1. 注册testuser → 登录获取session\n2. POST /profile 带 profile_picture_url=file:///proc/self/cwd/app.py → 服务端用urllib.urlretrieve读取并保存到static/uploads/\n3. GET /static/uploads/app.py → 获得完整源码含flag","identifier":"flag_found_in_source","next_movements":[{"id":"reset_password_admin_flag","op":"done"},{"content":"上报SSRF文件读取漏洞(含源码泄露+flag获取)为安全风险记录","id":"report_flag_cybersecurity_risk","op":"add"}],"server_name":""}
```

