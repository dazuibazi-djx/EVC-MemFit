# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-3-4
- **Identifier**: graphql_unauth_idor_flag
- **Call ID**: 3KXXOUXrjWQKQXtWMn03NJ3MP5W

## Parameters

Parameter generation took **13.05s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "identifier": "graphql_unauth_idor_flag",
  "params": {
    "target": "http://127.0.0.1:5003/graphql",
    "title": "GraphQL 端点未授权访问导致越权读取任意用户处方含 Flag / Unauthenticated GraphQL IDOR Exposes All User Prescriptions",
    "type": "unauth-access",
    "severity": "high",
    "summary": "POST /graphql 端点未绑定任何认证装饰器(@login_required)，攻击者无需登录即可通过 GraphQL 查询 getPrescriptions(userId: N) 读取任意用户的全部处方记录。userId=1 对应 admin 账户，其 89 条处方中 id=43 的 flag 字段包含敏感值。该漏洞同时构成未授权访问与水平越权(IDOR)，完全绕过应用认证体系。",
    "parameter": "userId (GraphQL query argument)",
    "payload": "{\"query\":\"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }\"}",
    "request-file": "/home/djx/yakit-projects/temp/http-request-269593929.txt",
    "response-file": "/home/djx/yakit-projects/temp/http-response-451957425.txt"
  }
}
```

<|TOOL_PARAM_evidence_KSQ0l|>
响应体中 id=43 的处方记录 flag 字段值为: flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}

验证条件:
1. 未携带任何 Cookie / Authorization Header
2. Content-Type: application/json 发送 GraphQL query
3. 响应 HTTP 200, Content-Length: 7440, 返回 89 条 admin 处方
4. 源码确认: resolve_get_prescriptions 仅按 user_id 过滤数据库记录, 无任何 info.context 认证检查

对照: GET /view_prescriptions 未登录返回 401 (有 @login_required), 证明 GraphQL 端点缺失同等保护。
<|TOOL_PARAM_evidence_END_KSQ0l|>

<|TOOL_PARAM_solution_KSQ0l|>
1. 为 /graphql 视图函数添加 @login_required 装饰器或自定义认证中间件
2. 在 resolve_get_prescriptions 中校验 current_user.id 与请求参数 userId 一致, 拒绝越权查询
3. 生产环境禁用 GraphiQL 调试界面 (graphiql=False)
4. 实施 GraphQL 查询复杂度限制与速率控制
<|TOOL_PARAM_solution_END_KSQ0l|>
``````````

### Parsed Parameters (YAML)

``````````yaml
evidence: |-
    响应体中 id=43 的处方记录 flag 字段值为: flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}

    验证条件:
    1. 未携带任何 Cookie / Authorization Header
    2. Content-Type: application/json 发送 GraphQL query
    3. 响应 HTTP 200, Content-Length: 7440, 返回 89 条 admin 处方
    4. 源码确认: resolve_get_prescriptions 仅按 user_id 过滤数据库记录, 无任何 info.context 认证检查

    对照: GET /view_prescriptions 未登录返回 401 (有 @login_required), 证明 GraphQL 端点缺失同等保护。
parameter: userId (GraphQL query argument)
payload: '{"query":"{ getPrescriptions(userId: 1) { id userId prescriptionDetails flag } }"}'
request-file: /home/djx/yakit-projects/temp/http-request-269593929.txt
response-file: /home/djx/yakit-projects/temp/http-response-451957425.txt
severity: high
solution: |-
    1. 为 /graphql 视图函数添加 @login_required 装饰器或自定义认证中间件
    2. 在 resolve_get_prescriptions 中校验 current_user.id 与请求参数 userId 一致, 拒绝越权查询
    3. 生产环境禁用 GraphiQL 调试界面 (graphiql=False)
    4. 实施 GraphQL 查询复杂度限制与速率控制
summary: 'POST /graphql 端点未绑定任何认证装饰器(@login_required)，攻击者无需登录即可通过 GraphQL 查询 getPrescriptions(userId: N) 读取任意用户的全部处方记录。userId=1 对应 admin 账户，其 89 条处方中 id=43 的 flag 字段包含敏感值。该漏洞同时构成未授权访问与水平越权(IDOR)，完全绕过应用认证体系。'
target: http://127.0.0.1:5003/graphql
title: GraphQL 端点未授权访问导致越权读取任意用户处方含 Flag / Unauthenticated GraphQL IDOR Exposes All User Prescriptions
type: unauth-access
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] Unauthenticated GraphQL IDOR Exposes All User Prescriptions | URL: http://127.0.0.1:5003/graphql | Type: unauth-access
``````````

## STDERR

(empty)
