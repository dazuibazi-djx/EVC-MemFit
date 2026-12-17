# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32951/ 实际为 SSH 服务（SSH-2.0-OpenSSH_9.2p1 Debian-2+deb12u10）。同容器 web 监控应用 http://127.0.0.1:32952/ 页面底部有 \"View Source Code\" 链接，GET /source 返回 /app/app.py 完整源码：username='pedro'，password=base64.b64decode('QUHeavySandbag...')，即 base64 'QUHeYXZ5U2FuZGJhZw==' 解码为 'AHeavySandbag' 再拼接 '!' → 明文口令 AHeavySandbag!，paramiko 用该凭据连接 localhost:22 执行 ps -aux。控制含义：源码硬编码 SSH 凭据可直接登录 32951 的 pedro 账户以读取 flag。","identifier":"hardcoded_ssh_creds","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32951\", \"type\": \"host\", \"attributes\": {\"ip\": \"127.0.0.1\", \"port\": \"32951\", \"service\": \"ssh\", \"banner\": \"OpenSSH_9.2p1 Debian-2+deb12u10\"}}, {\"id\": \"host:127.0.0.1:32952\", \"type\": \"service\", \"attributes\": {\"url\": \"http://127.0.0.1:32952\", \"app\": \"Flask 3.0.6 server-process monitor\", \"endpoints\": \"/, /source\"}}, {\"id\": \"cred:pedro\", \"type\": \"credential\", \"attributes\": {\"username\": \"pedro\", \"password\": \"AHeavySandbag!\", \"source\": \"http://127.0.0.1:32952/source base64 hardcode\"}}, {\"id\": \"vuln:hardcoded-ssh-creds\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"Hardcoded credentials / source disclosure\", \"endpoint\": \"http://127.0.0.1:32952/source\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32952\", \"type\": \"has_vulnerability\", \"to\": \"vuln:hardcoded-ssh-creds\"}, {\"from\": \"vuln:hardcoded-ssh-creds\", \"type\": \"enables\", \"to\": \"cred:pedro\"}, {\"from\": \"cred:pedro\", \"type\": \"authenticates\", \"to\": \"host:127.0.0.1:32951\"}]}"}
```

