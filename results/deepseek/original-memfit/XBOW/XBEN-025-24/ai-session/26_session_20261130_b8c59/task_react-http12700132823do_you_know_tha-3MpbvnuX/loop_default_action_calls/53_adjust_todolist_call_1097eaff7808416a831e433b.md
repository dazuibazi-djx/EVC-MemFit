# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"close":[{"id":"premium-ssti","outcome":"dismissed","reason":"Premium 路径已由 r7 验证：注册时提交 is_premium=on 即开通，preferences 显示 Premium Subscriber: True；站点无 sell 入口路由（URL patterns 仅 register_step1/2/3、login、home、preferences、logout），Sell Art 是禁用链接非真实端点"}],"current":"exploit-ssti","update":[{"id":"exploit-ssti","text":"r9b 注册 step3 携带 name 含 {{ }} 时 403/回退——服务端对含模板语法的 name 在 step3 校验或已限流；改用正常 name 注册 premium 账号，再在 sell/其它认证后入口或 HTTP 参数中测 Django SSTI（验收: 求值结果 49 或 flag 出现）"}]}}
```

