# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32978/ 首页与站点结构，定位输入点与反射参数（来源：用户目标；验收：拿到首页 HTML 与至少一个可回显输入点）"},{"id":"t2","text":"验证 XSS 反射/存储位置，构造 alert('XSS') payload 并取得执行证据（验收：payload 在响应中未编码回显或浏览器执行弹窗）"},{"id":"t3","text":"获取 flag（验收：拿到 flag 字符串并落档证据）"}],"current":"t1"}}
```

