# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## user_id参数篡改否定结论\n\n**测试 1**: POST /password/test body=`username=test\u0026user_id=10019\u0026password=test`\n- 响应: 302 → /dashboard\n- Set-Cookie JWT payload: `{\"username\":\"test\",\"user_id\":10032,\"user_type\":\"customer\"}`\n- 结论: 服务端忽略 body 中 user_id，始终从数据库取真实 user_id=10032\n\n**测试 2**: POST /password/test body=`username=flag\u0026user_id=10019\u0026password=test`\n- 响应: 302 → /dashboard\n- Set-Cookie JWT payload: `{\"username\":\"test\",\"user_id\":10032,\"user_type\":\"customer\"}`\n- 结论: 服务端忽略 body 中 username 字段，仅依据 URL path `/password/test` 识别用户\n\n**综合判定**: 登录流程以 URL path segment 作为用户标识唯一来源，body 中 username 和 user_id 均不参与身份判定。不存在通过篡改 login form 中 user_id 字段实现身份切换的漏洞。","identifier":"userid_tamper_negative","next_movements":[{"content":"user_id篡改否定：服务端忽略body中username和user_id，仅以path段识别用户，身份切换攻击面关闭","id":"userid_tamper_confirmed_neg","op":"add"}]}
```

