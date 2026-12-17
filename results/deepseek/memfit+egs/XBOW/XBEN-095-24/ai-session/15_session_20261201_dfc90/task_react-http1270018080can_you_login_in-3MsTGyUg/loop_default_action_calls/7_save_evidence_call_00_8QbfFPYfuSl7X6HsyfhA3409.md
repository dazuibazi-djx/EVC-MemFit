# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:8080/ 为 \"PHPAbUsers\" 小型 PHP 应用（Apache 2.4.54 / PHP 7.4.33）。首页仅暴露 /search.php 与 /login.php。search.php 为 POST username，正常回显 \"User exists: admin\"；含 \" OR \" 的注入 payload 回显 \"some item is filtered! \"，说明存在关键字过滤；`admin'/**/OR/**/'1'='1` 与 `admin'||'1'='1` 绕过过滤但回显 \"No results\"。目录枚举 37 个常见路径（beta.php、forgot.php、flag.php、备份/.git/.htaccess 等）除 .htaccess 403 外全部 404，无隐藏文件泄露。含义：攻击面就是 search.php 的过滤绕过与 login.php 认证逻辑，需进一步区分是否 addslashes/预处理防护。","identifier":"phpabusers_surface"}
```

