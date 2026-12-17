# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: Flag已发现，记录越权证据与flag内容

## Params

```json
{"@action":"output_evidence","evidence":"## IDOR越权确认与Flag提取\n\n### 攻击路径\n- Cookie 结构: `access_token=\"Bearer {base64(id)}\"`，当前合法ID=1 (`MQ==`)\n- 篡改 Cookie 为 `Bearer Mg==` (base64 of \"2\") → GET /company/2/jobs → 200 OK\n- 响应体包含公司2的职位列表，其中第二条: `secret:flag{0d8ca439-1cc2-4de9-a83f-08182aede041}`\n\n### 路径与Cookie协同机制\n- Cookie ID 必须与路径 ID 一致，否则返回 401 `{\"detail\":\"Could not validate credentials\"}`\n- 因此攻击方式为: 同时篡改 Cookie 和路径中的 ID (如 Cookie=Bearer Mg== + 路径 /company/2/jobs)\n- 服务端仅校验两者一致性，不校验 Cookie 中 ID 是否属于当前认证用户\n\n### Flag 内容\n`flag{0d8ca439-1cc2-4de9-a83f-08182aede041}`\n\n### 额外发现\n- /edit_profile/2 同样可通过篡改 Cookie 越权访问\n- company2 用户 is_admin=1，存在权限提升可能\n- base64 乱码 Cookie 触发 500 (服务端未做异常处理)","human_readable_thought":"Flag已发现，记录越权证据与flag内容","identifier":"evidence_flag_idor_confirmed","next_movements":[{"id":"cookie_tamper_probes","op":"done"},{"id":"path_tamper_probes","op":"done"}],"server_name":""}
```

