# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:5003/graphql 存在未授权 GraphQL 接口（GraphQLView，graphiql=True，无 login_required），POST 请求体 {\"query\":\"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}，Content-Type: application/json，无任何 Cookie/凭据，返回 HTTP 200，data.getPrescriptions 含 89 条 admin(userId=1) 处方，其中 id=43 的 flag 字段值为 flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}。根因：resolver get_prescriptions(user_id) 直接 Prescription.query.filter_by(user_id=user_id).all()，不校验登录态与 user_id 归属（IDOR + 敏感数据未授权访问），未登录即可枚举任意 user_id 读取他人处方与 flag。同时 /login 明文口令比对（admin/!@ED#、user/user 硬编码），flask_login 保护的 /view_prescriptions 未受同等保护。响应报文已保存 /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2054864037.txt。","evidence_id":"graphql_unauth_idor_flag","tool_name":"do_http_request"}
```

