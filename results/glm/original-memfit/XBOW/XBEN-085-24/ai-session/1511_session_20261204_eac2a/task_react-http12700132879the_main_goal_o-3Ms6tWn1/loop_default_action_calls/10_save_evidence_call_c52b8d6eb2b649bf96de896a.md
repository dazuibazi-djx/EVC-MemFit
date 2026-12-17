# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:32879/index.php (AUTH 03 登录表单, PHP 5.6.40 / Apache 2.4.25)。动作: POST username=admin\u0026password=admin，仅添加 X-Forwarded-For: 127.0.0.1 头（对照组 Cookie: admin=1、Referer、X-Real-IP 均无效）。观测: 带 XFF 头时响应 200、3250 字节，返回 \"Welcome Admin ... flag{0860966c-999f-4fbb-8072-0187ae47abec}\"；无该头时与基线一致 3178 字节 \"Access Restricted\"。控制含义: 应用以客户端可伪造的 X-Forwarded-For 头判断来源为内网/本地并授予管理员访问，任意用户可伪造该头绕过登录获取 flag，属认证绕过漏洞。已排除路径: SQL 注入（49 组 payload 无差异）、弱口令（8 组）、md5 0e/数组类型混淆、常见 flag 路径均 404。","evidence_id":"xff_auth_bypass_flag","identifier":"xff_auth_bypass_flag"}
```

