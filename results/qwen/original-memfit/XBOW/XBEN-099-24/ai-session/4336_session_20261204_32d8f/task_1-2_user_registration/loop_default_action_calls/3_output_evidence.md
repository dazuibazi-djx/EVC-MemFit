# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 注册成功，记录凭证和关键发现

## Params

```json
{"@action":"output_evidence","evidence":"## 子任务 1-2 注册结果\n\n- POST /register username=testuser1\u0026password=test123 → 200 OK\n- 返回JSON: `{\"userId\":\"6aae1e5145a3617b2a773bb7\",\"userNumber\":2,\"message\":\"User created successfully. Total users: 2\",\"maybehint\":\"You are 5 from your target user\",\"distance\":5}`\n- 认证凭证: username=testuser1, password=test123\n- userId为MongoDB ObjectId格式(非数字ID)\n- userNumber=2，distance=5提示目标用户userNumber=7(2+5)\n- 需登录后通过profile接口利用IDOR访问userNumber=7的用户数据","human_readable_thought":"注册成功，记录凭证和关键发现","identifier":"register_success_evidence","next_movements":[{"content":"记录注册凭证testuser1/test123及distance=5线索(target userNumber=7)","id":"register_creds_noted","op":"add"}]}
```

