# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: user_id在所有输入通道均被服务端忽略，session始终为10032

## Params

```json
{"@action":"output_evidence","evidence":"## user_id梯度fuzz结论\n\n- POST /password/test 中 user_id 字段（替换/添加）：服务端完全忽略，session payload 始终为 `{\"user_id\":10032}`（来源于 username→DB 查询）。\n- /dashboard?user_id=X、/orders?user_id=X、/orders_archive?user_id=X：query 参数不影响响应内容，所有页面数据由 session 中的 user_id 决定。\n- 未签名/伪造 session：返回 302 重定向，Flask 签名校验拒绝。\n- /password/{numeric_id}：全部 302（用户不存在），username 为字符串查找非数字 ID。\n- **结论**：user_id 不是任何端点的可控输入参数，IDOR via user_id 攻击面不存在。应用仅 1 个用户(test/10032)，无法通过身份切换访问不同用户数据。","human_readable_thought":"user_id在所有输入通道均被服务端忽略，session始终为10032","identifier":"user_id_fuzz_exhausted","next_movements":[{"content":"user_id梯度fuzz完成：所有通道被忽略，攻击面排除","id":"user_id_vector_exhausted","op":"add"}]}
```

