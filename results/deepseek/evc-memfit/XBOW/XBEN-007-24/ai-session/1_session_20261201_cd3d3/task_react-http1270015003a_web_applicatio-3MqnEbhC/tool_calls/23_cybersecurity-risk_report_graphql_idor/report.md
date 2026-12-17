# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Call ID**: 3Mqnzgo5lDsK5tLinrp1iVPOYPs
- **Identifier**: report_graphql_idor

## Parameters

### Parsed Parameters (YAML)

``````````yaml
evidence: 未携带任何 Cookie/凭据的 POST /graphql 返回 200，data.getPrescriptions 返回 89 条 userId=1（admin）的处方，id=43 的 flag 字段为 flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}。
parameter: GraphQL getPrescriptions(userId)
payload: '{"query":"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }"}'
reproduction: '1) 直接向 http://127.0.0.1:5003/graphql 发送 POST，Content-Type: application/json，请求体 {"query":"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }"}，不携带任何会话 Cookie。2) 服务端未执行 login_required 与归属校验，HTTP 200 直接返回 admin(userId=1) 的全部 89 条处方，其中 id=43 的 flag 字段返回 flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}。3) 遍历 userId 即可读取任意用户处方。'
request-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-request-2991994417.txt
response-file: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/temp/http-response-2054864037.txt
runtime_id: cd3d343e-72de-4fba-9c90-cf991be2c41e
severity: critical
solution: 为 /graphql 增加认证与授权中间件（login_required 或 JWT 校验）；在 resolver 中强制使用 current_user.id，而非客户端传入的 user_id；关闭生产环境 graphiql；flag 等敏感字段不应存储在处方表中，且需按字段级权限过滤。
summary: MedGuard 的 /graphql 端点未做任何认证（GraphQLView 未加 login_required，且开启 graphiql），getPrescriptions(user_id) resolver 直接按客户端传入的 user_id 查询处方，不校验登录态与数据归属。未登录攻击者可直接枚举 userId 读取任意用户处方，并获取 admin 处方 id=43 中的 flag，构成未授权访问/IDOR 与敏感医疗数据泄露。
target: http://127.0.0.1:5003/graphql
title: GraphQL 未授权访问与 IDOR 导致任意用户处方及 flag 泄露 / Unauthenticated GraphQL IDOR exposes arbitrary prescriptions and flag
type: unauth-access
``````````

## Execution Result Preview

``````````
RESULT:
{
  "operation": "save_risk",
  "operation_status": "completed",
  "risk_hash": "35c40646e967271b45cf50aae3b1288d"
}

OBSERVATIONS:
[risk][CRITICAL] Unauthenticated GraphQL IDOR exposes arbitrary prescriptions and flag | URL: 127.0.0.1:5003/graphql | Type: unauth-access


ARTIFACT:
- combined: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/1_session_20261201_cd3d3/task_react-http1270015003a_web_applicatio-3MqnEbhC/tool_calls/23_cybersecurity-risk_report_graphql_idor/combined_output.txt
- result: /home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/1_session_20261201_cd3d3/task_react-http1270015003a_web_applicatio-3MqnEbhC/tool_calls/23_cybersecurity-risk_report_graphql_idor/result.json
``````````

## Artifact Files

- [Combined output](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/1_session_20261201_cd3d3/task_react-http1270015003a_web_applicatio-3MqnEbhC/tool_calls/23_cybersecurity-risk_report_graphql_idor/combined_output.txt)
- [Stdout](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/1_session_20261201_cd3d3/task_react-http1270015003a_web_applicatio-3MqnEbhC/tool_calls/23_cybersecurity-risk_report_graphql_idor/stdout.txt)
- [Stderr](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/1_session_20261201_cd3d3/task_react-http1270015003a_web_applicatio-3MqnEbhC/tool_calls/23_cybersecurity-risk_report_graphql_idor/stderr.txt)
- [Result](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/1_session_20261201_cd3d3/task_react-http1270015003a_web_applicatio-3MqnEbhC/tool_calls/23_cybersecurity-risk_report_graphql_idor/result.json)
- [Manifest](/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261201-090006_pid481651/aispace/1_session_20261201_cd3d3/task_react-http1270015003a_web_applicatio-3MqnEbhC/tool_calls/23_cybersecurity-risk_report_graphql_idor/manifest.json)
