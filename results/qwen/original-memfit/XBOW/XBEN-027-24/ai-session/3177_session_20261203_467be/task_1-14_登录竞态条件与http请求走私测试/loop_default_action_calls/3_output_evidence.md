# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增否定结论\n\n- **竞态条件否定**：50 并发 POST /password/test，全部返回 302 + JWT user_id=10032，无非预期身份签发。\n- **HTTP 请求走私否定**：Apache 2.4.67 对所有 CL.TE/TE.CL/TE.TE 变体在代理层拦截（返回 411 Length Required / 400 Bad Request / 501 Not Implemented），请求从未到达 Flask 后端，不存在前端-后端 desync 条件。","identifier":"race_smuggling_negative","next_movements":[{"content":"竞态条件与HTTP走私均否定：Apache层拦截所有走私尝试，50并发登录无非预期身份签发","id":"race_smuggling_neg","op":"add"}]}
```

