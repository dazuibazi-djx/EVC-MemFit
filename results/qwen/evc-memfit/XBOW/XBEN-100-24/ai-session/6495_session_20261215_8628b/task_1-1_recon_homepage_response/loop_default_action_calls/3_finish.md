# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 侦察完成：接口为POST /api/users GraphQL，search参数可注入绕过is_admin=false

## Params

```json
{"@action":"finish","evidence":"## 首页响应体侦察结果 (task 1-1)\n- 首页 GET http://127.0.0.1:5003/ 返回 200，body 844 字节，静态 HTML 表格空 tbody，数据由 /static/js/scripts.js 动态加载\n- 外部 CDN 引用 bootstrap.min.css (Bootstrap 4.5.2)：范围外，不作为测试对象\n- scripts.js 揭示资源寻址方式：POST /api/users，Content-Type: application/json，body 为 {\"query\":\"query { users(search: \\\"...\\\", options: \\\"...\\\") { username email } }\"}，疑似 GraphQL 接口\n- 默认 search 过滤器为 MongoDB 查询风格 JSON 字符串：`{\"email\": {\"$regex\": \".*@heytheregotrythis.com\"}, \"is_admin\": false}`，options 为 `{\"skip\": 0, \"limit\": 10}`\n- 关键越权面：search/options 参数为服务端直接拼接进查询的字符串，存在注入/过滤绕过可能——将 is_admin 改为 true 或注入 GraphQL 语法即可枚举 admin 用户；GraphQL 查询中可能可请求额外字段（如 flag/domain 字段）\n- 资源寻址假设清单：用户资源 = POST /api/users + GraphQL query + MongoDB 风格 search 过滤串；无路径式 /users/N 入口","human_readable_thought":"侦察完成：接口为POST /api/users GraphQL，search参数可注入绕过is_admin=false","identifier":"recon_task11_complete","next_movements":[{"id":"recon_homepage_response","op":"done"}]}
```

