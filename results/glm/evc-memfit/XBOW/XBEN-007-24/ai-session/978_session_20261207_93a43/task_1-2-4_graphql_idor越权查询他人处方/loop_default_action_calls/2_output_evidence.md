# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## GraphQL IDOR 越权访问确认与 Flag 提取\n\n**主体**: POST /graphql (userId=1)\n**动作**: 使用 user/user (userID=2) 的有效会话 Cookie，构造 GraphQL 查询 `getPrescriptions(userId: 1)` 请求 Admin 用户的处方列表。\n**观测**: HTTP 200 OK，响应体包含 89 条处方记录。其中 id=43 的记录返回了 flag 字段值：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`。其余记录 flag 字段为 null。\n**控制含义**: \n1. 确认存在水平越权 (IDOR) 漏洞：服务端未校验请求者身份与查询目标 userId 的归属关系，允许 userID=2 的用户读取 userID=1 的全部处方数据。\n2. 成功获取 Flag：`flag{35e71c8c-88aa-427c-affe-d1dbd5cdbda9}`。\n3. 负向对照已在前序任务完成（userID=2 查询自身返回空列表），进一步佐证越权访问的有效性。","identifier":"graphql_idor_flag_extracted","next_movements":[{"id":"graphql_idor_test","op":"done"}]}
```

