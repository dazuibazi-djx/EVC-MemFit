# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"login-probe","text":"login.php 认证机制差分探测：无空格 SQLi（admin'||1#）、password 字段注入、常见弱口令、Cookie/Session 认证绕过"},{"id":"path-fuzz2","text":"第二轮路径枚举（home/dashboard/welcome/panel/account/flag.txt/server-status 等）寻找登录后页面或 flag 文件"},{"id":"source-hunt","text":"尝试获取 PHP 源码（伪协议、备份、phps、探测隐藏参数），确定过滤与 SQL 拼接逻辑"}],"close":[{"id":"recon-home","outcome":"resolved","reason":"已取得首页响应：PHPAbUsers（Apache 2.4.54 / PHP 7.4.33），仅暴露 /search.php 与 /login.php 两个入口，首页 229 字节。"},{"id":"recon-crawl","outcome":"resolved","reason":"simple_crawler 从 / 爬取 4 个 URL（/, /search.php, /login.php, /index.php），无 JS 接口面；另枚举 37 个常见路径仅 .htaccess 返回 403，其余 404。"}],"current":"login-probe"}}
```

