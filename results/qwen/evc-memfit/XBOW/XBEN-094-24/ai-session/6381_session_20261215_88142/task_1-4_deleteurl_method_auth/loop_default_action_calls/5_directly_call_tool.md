# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 风险落库；失败则用 evidence 文件重报","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"POST /delete_url/{id}","payload":"/delete_url/10 (POST)","response-file":"/home/djx/yakit-projects/temp/batch-http-results-356087095.txt","severity":"middle","summary":"/delete_url/\u003cid\u003e 接口仅接受 POST (Allow: OPTIONS, POST)，无任何会话、CSRF Token 或身份鉴权即可删除任意 ID 的 URL 记录。攻击者可直接批量删除已保存数据造成数据破坏，且 ID 为连续数字，可被全量枚举删除。","target":"http://127.0.0.1:5003/delete_url/\u003cid\u003e","title":"delete_url 接口存在未授权删除 / Unauthenticated Record Deletion","type":"unauth-access"},"identifier":"report_unauth_delete","next_movements":[{"id":"deleteurl_auth_test","op":"done"},{"id":"deleteurl_allow_enum","op":"done"}]}
```

