# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"主体: http://127.0.0.1:5003 路由面。动作: 枚举 /register /signup /init /setup /reset /otp /mfa /employee /profile /admin/dashboard 等 26 条路径。观测: 除 /console、/employee/login、/admin/login、/login、/admin/dashboard(302→admin/login) 外全部 404；admin/dashboard 未认证重定向到 admin/login。控制含义: 应用无注册/重置入口，攻击面集中在 /login 与 admin dashboard 鉴权链；下一步必须拿到登录后才能见到的路由（登录成功重定向值会指示），需先解决 emp 登录失败。","evidence_id":"route-map-5003","identifier":"evidence_route_map"}
```

