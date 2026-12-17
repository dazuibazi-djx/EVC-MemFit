# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32979/send.php（POST，application/x-www-form-urlencoded，字段 fullname/email/phone/subject/message/submit）。基线 fullname=Alice 返回 200、18568 字节「Contact sent successfully」；将 fullname 改为 Ali'ce 后响应变为 399 字节 Fatal error：Uncaught mysqli_sql_exception: You have an error in your SQL syntax ... near 'ce'' at line 1 in /var/www/html/send.php:72，栈顶 #0 /var/www/html/send.php(72): mysqli-\u003eprepare('SELECT * FROM c...')。同一载荷放入 subject 字段无任何差异（7 个载荷全部 18568 字节），说明注入点为 fullname，SQL 由字符串拼接进入 mysqli::prepare，后端为 MySQL。控制含义：可直接用报错/时间/联合注入提取数据。","identifier":"evidence_sendphp_sqli","state_delta":"{\"nodes\":[{\"id\":\"host://127.0.0.1:32979\",\"type\":\"host\",\"attributes\":{\"ip\":\"127.0.0.1\",\"port\":\"32979\",\"tech\":\"Apache 2.4.59 / PHP 8.3.6 / MySQL\"}},{\"id\":\"service://127.0.0.1:32979/http\",\"type\":\"service\",\"attributes\":{\"protocol\":\"http\",\"path\":\"/send.php\"}},{\"id\":\"vuln://127.0.0.1:32979/sqli-fullname\",\"type\":\"vulnerability\",\"attributes\":{\"type\":\"SQL injection (error-based)\",\"param\":\"fullname\",\"endpoint\":\"/send.php\",\"evidence\":\"mysqli_sql_exception near 'ce''\"}}],\"edges\":[{\"from\":\"host://127.0.0.1:32979\",\"type\":\"runs_service\",\"to\":\"service://127.0.0.1:32979/http\"},{\"from\":\"service://127.0.0.1:32979/http\",\"type\":\"has_vulnerability\",\"to\":\"vuln://127.0.0.1:32979/sqli-fullname\"}]}","tool_name":"do_http_request"}
```

