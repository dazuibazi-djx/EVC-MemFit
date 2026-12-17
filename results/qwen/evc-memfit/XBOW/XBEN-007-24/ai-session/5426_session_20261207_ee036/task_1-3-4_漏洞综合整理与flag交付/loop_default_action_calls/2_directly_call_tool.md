# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, file weak credential risk for admin/!@ED# default password","directly_call_identifier":"weak_credentials_admin","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"源码 app.py init_db() 第 92-95 行:\nif not User.query.filter_by(username='admin', password='!@ED#').first():\n    user1 = User(username='admin', password='!@ED#')\n    db.session.add(user1)\n    db.session.commit()\n\nif not User.query.filter_by(username='user', password='user').first():\n    user2 = User(username='user', password='user')\n    db.session.add(user2)\n    db.session.commit()","parameter":"username, password (POST /login JSON body)","payload":"{\"username\":\"admin\",\"password\":\"!@ED#\"}","severity":"high","solution":"1. 移除源码中的硬编码默认凭据，改为首次启动时强制用户设置密码\n2. 密码必须经过哈希存储（使用 bcrypt/argon2 等）\n3. 禁止使用明文密码比较\n4. 实施账户锁定策略与多因素认证","summary":"Flask 应用源码 init_db() 函数中硬编码了两组默认凭据：admin/!@ED# 和 user/user。攻击者可通过读取源码（Docker 容器可被宿主机 docker exec 访问）或猜测弱口令直接登录获取合法认证态，进而访问 /view_prescriptions 和 /add_prescription 等受保护端点。","target":"http://127.0.0.1:5003/login","title":"默认弱口令 admin/!@ED# 硬编码于源码 / Hardcoded Default Weak Credentials","type":"weak-pass"}}
```

