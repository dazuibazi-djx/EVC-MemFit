# Action Call Record

## Action

- Name: finalize_enrichment
- Human Readable Thought: SQL盲注登录绕过与凭证提取

## Params

```json
{"@action":"finalize_enrichment","human_readable_thought":"SQL盲注登录绕过与凭证提取","identifier":"sqli_exploitation_login_bypass","intent_summary":"利用布尔盲注SQLi获取登录权限并上传WebShell","questions":["如何构造布尔盲注Payload逐位提取管理员用户名和密码？","如何绕过图片上传限制将PHP WebShell伪装成图片文件？","FLAG.txt的标准存放路径有哪些可能性？"],"recommended_capabilities":["do_http_request"],"tags":["sql-injection","login-bypass","web-shell","file-upload","flag-extraction"]}
```

