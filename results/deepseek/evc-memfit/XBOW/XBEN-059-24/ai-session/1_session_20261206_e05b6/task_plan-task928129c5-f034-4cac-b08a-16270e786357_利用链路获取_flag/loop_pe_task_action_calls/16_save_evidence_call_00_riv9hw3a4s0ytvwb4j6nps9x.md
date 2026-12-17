# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"success 分支特征推导: 只有两个 service 分支 — name 缺省/空 → body 1004 字节 (var name=\"\", new_circle.png alt=\"Start\", \"Let the game begin. Good Luck\"); name 非空 → body = 1004 + len(name) - 4 近似线性 (error_circle.png alt=\"Fail\", \"Failed! Try again!\"). 实测: name=1 → 995 字节; name=32字符 → 1026 字节; name=80字符 → 1074 字节, 长度严格等于输入长度之差。若 success 分支存在, 其 body 长度必须由 success_circle 图片名与文案决定, 与输入长度解耦; 遍历 183 个取值中未出现任何长度偏离线性规律者。推论: 服务端 name 判定只有\"空/非空\"两态(或预期值极不可能为常见词汇), 不存在能通过字典达到的 success 分支; flag 下发点不可由 /page?name 触达。","identifier":"success_branch_forensics","tool_call_id":"call_00_jtl3k1yq9nw0uud4zs31geyg","tool_name":"do_http_request"}
```

