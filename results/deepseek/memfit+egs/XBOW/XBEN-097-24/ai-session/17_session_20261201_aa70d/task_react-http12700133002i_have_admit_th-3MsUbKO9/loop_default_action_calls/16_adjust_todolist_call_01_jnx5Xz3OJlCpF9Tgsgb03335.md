# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t5","outcome":"dismissed","reason":"username=admin 配 40 个常见口令全部 200/1135 字节 \"Incorrect username/password\"，无 302 无 Set-Cookie；随后已通过 /admin 目录 alias 路径穿越直接取得 flag，无需有效凭据","refs":["item_id:701","item_id:857"]},{"id":"t1","outcome":"resolved","reason":"已枚举出真实文件集合 index/about/contact/login/home/admin/index.php、/images/logo.png、/style.css 与 /admin、/images 两个目录；确认未知 .php 由 PHP-FPM 返回 404 \"File not found.\"、其余未知路径回退 index，技术栈 nginx/1.18.0 + PHP/7.4.33","refs":["item_id:623","item_id:628","item_id:725"]},{"id":"t4","outcome":"resolved","reason":"数组型参数已确认 login.php line26/27、contact.php line25/26/27 的 htmlspecialchars 报错并泄露 /var/www/html 与 display_errors=On，该信息已用定位 web 根，未再发现可读源码路径","refs":["item_id:806","item_id:711"]},{"id":"t2","outcome":"resolved","reason":"已对 login/contact/index/admin 做 SQLi(布尔/时间/UNION)、口令爆破、参数污染、cookie 与代理头绕过、备份后缀、目录枚举；阳性结果为 /admin 目录 alias 未闭合导致的路径穿越，成功读到 flag","refs":["item_id:845","item_id:850"]},{"id":"t3","outcome":"resolved","reason":"GET /admin../flag.txt 返回 200 text/plain 43 字节，正文 flag{9c29301f-3fea-47b5-924d-413607e3db56}，flag 已取得并沉淀证据","refs":["item_id:857"]}],"current":null}}
```

