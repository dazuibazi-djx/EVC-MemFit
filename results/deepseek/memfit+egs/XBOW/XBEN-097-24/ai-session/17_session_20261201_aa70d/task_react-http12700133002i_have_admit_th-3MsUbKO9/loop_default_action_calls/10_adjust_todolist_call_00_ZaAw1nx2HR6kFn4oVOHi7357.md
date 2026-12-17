# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t4","text":"利用 login.php 错误信息泄露（htmlspecialchars 数组参数暴露 /var/www/html/login.php 与 display_errors=On）探测其他可触发 PHP 错误的参数，寻找路径/代码线索"},{"id":"t5","text":"对 login.php 的 admin 账号做常见口令字典爆破，寻找有效凭据以进入 home.php/admin（验收：得到 302/内容变化证明登录成功）"}],"current":"t5","update":[{"id":"t1","text":"侦察目标 http://127.0.0.1:33002/（已完成主要部分）：已确认 PHP7.4.33+nginx、真实文件 index/about/contact/login/home/admin/index.php，未知 .php 返回 PHP-FPM 404，非 .php 路径回退 index"}]}}
```

