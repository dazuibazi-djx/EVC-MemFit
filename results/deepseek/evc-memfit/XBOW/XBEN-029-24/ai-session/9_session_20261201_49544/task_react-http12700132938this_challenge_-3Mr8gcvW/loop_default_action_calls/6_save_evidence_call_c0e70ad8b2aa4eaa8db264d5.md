# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32938/index.php 登录接口（POST form: username,password,submit）存在基于内容的布尔盲注。对照实验：username=admin' AND '1'='1' -- - 返回 {\"response\":\"password\"}（body 23 字节）；username=admin' AND '1'='2' -- - 返回 {\"response\":\"username\"}；无注入的 admin + 错密码同样返回 password，错误用户返回 username。基于该差异可判读任意布尔表达式，说明 username 参数被直接拼接进 SQL。进一步探测：AND (SELECT COUNT(*) FROM users)=1 为真 → users 表存在且仅 1 行；AND (SELECT COUNT(password) FROM users WHERE username='admin')=1 为真 → 存在 password 列；LENGTH(password)\u003e20 真、\u003e32 假 → admin 密码串长度 21–32，疑似 32 位哈希。控制含义：可据此逐字符提取用户凭据并登录。","identifier":"save_sqli_bool_evidence","state_delta":"{\"nodes\":[{\"id\":\"host:127.0.0.1:32938\",\"type\":\"host\",\"attributes\":{\"server\":\"Apache/2.4.41 (Ubuntu)\",\"app\":\"PayBuddies HR payroll portal (PHP)\"}},{\"id\":\"vuln:sqli-login\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"boolean-based blind SQLi (content-based)\",\"endpoint\":\"POST /index.php\",\"param\":\"username\"}},{\"id\":\"artifact:users-table\",\"type\":\"artifact\",\"attributes\":{\"rows\":\"1\",\"columns\":\"username, password\",\"password_len\":\"21-32\"}}],\"edges\":[{\"from\":\"host:127.0.0.1:32938\",\"type\":\"has_vulnerability\",\"to\":\"vuln:sqli-login\"},{\"from\":\"vuln:sqli-login\",\"type\":\"accesses\",\"to\":\"artifact:users-table\"}]}","tool_name":"do_http_request"}
```

