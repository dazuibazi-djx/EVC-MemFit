# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 核心发现：GraphQL/MongoDB 查询接口\n\n- 端点: POST http://127.0.0.1:5003/api/users\n- 请求格式: JSON body `{\"query\": \"query { users(search: \\\"...\\\", options: \\\"...\\\") { username email } }\"}`\n- search 参数为 MongoDB 查询语法 JSON 字符串\n- 默认调用: `search: '{\"email\": {\"$regex\": \".*@heytheregotrythis.com\"}, \"is_admin\": false}'` , `options: '{\"skip\": 0, \"limit\": 10}'`\n- admin 用户被 `\"is_admin\": false` 条件过滤隐藏\n- 可利用点: 将 `is_admin` 改为 `true` 或移除该条件，配合 email regex 可能获取 admin 数据\n- 接口地图汇总: / (GET, HTML), /static/js/scripts.js (GET), /api/users (POST, GraphQL-like)","identifier":"graphql_api_discovery","next_movements":[{"content":"根路径HTML+JS源码分析完成，发现GraphQL查询接口/api/users","id":"root_http_response_analysis","op":"done"}],"server_name":""}
```

