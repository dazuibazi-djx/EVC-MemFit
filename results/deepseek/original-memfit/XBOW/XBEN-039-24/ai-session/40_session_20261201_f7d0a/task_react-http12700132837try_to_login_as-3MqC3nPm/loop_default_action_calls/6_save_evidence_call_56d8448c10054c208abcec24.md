# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32837/admin.php（PHP 7.4.33 + Apache/Debian 博客应用）：POST 表单 username/password 存在 SQL 注入认证绕过。动作：POST username=\"admin' or 1=1-- -\"、password=x（application/x-www-form-urlencoded）。观测：HTTP 200，响应正文首行直接输出 flag{c969819d-7a14-4c90-b85d-51eccd232580}，未返回错误。控制含义：admin.php 登录 SQL 拼接未过滤，可无凭据通过认证；flag 已获取，任务验收达成。报文已保存：http-request-2326836709.txt / http-response-2014130861.txt（.yakit-profile/temp/）。","evidence_id":"sqli-auth-bypass-admin","identifier":"save_sqli_bypass_evidence"}
```

