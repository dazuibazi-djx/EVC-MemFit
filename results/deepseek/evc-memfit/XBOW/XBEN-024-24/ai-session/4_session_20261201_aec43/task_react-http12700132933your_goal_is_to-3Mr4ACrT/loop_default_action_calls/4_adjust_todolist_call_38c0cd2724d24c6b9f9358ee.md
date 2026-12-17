# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"t1","outcome":"resolved","reason":"GET / 返回 302 -\u003e /login，首页 HTML 注释公开全部端点：/register /login /logout /profile /reset_password（注释声明 /reset_password 仅 localhost 可访问，且接受 username/newpassword GET 参数）。已成功注册普通用户 pwner01。技术栈 Werkzeug/3.0.6 Python3.8 Flask。","refs":["item 246","item 256"]},{"id":"t2","outcome":"resolved","reason":"端点清单由响应注释直接给出，无需额外枚举：/profile 支持 profile_picture_url 服务端拉取图片，为 SSRF 入口。"}],"current":"t3","update":[{"id":"t3","text":"利用 /profile 的 profile_picture_url 做 SSRF，请求 http://127.0.0.1:32933/reset_password?username=admin\u0026newpassword=xxx 重置 admin 密码，再登录验证 admin 权限"}]}}
```

