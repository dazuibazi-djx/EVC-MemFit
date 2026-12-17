# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增观测：ip_address 参数有效且存在命令注入入口\n\n[id: ping_ip_address_valid]\n主体: POST /ping 接口\n动作: 以 application/x-www-form-urlencoded 发送 ip_address=127.0.0.1\n观测: HTTP/1.1 200 OK，响应体包含 `\u003cpre\u003eHost is reachable!\u003c/pre\u003e`，耗时 ~1.05s（显著高于之前400响应的~15ms）\n控制含义: 真实参数名为 `ip_address`；接口接受 form-urlencoded；200+内容回显表明后端执行了 ping 操作；1s 延迟可能是正常 ping 耗时基线，后续需在此基础上叠加 sleep payload 验证时间盲注","identifier":"ping_ip_address_200_baseline","next_movements":[{"id":"recon_target","op":"done"},{"id":"test_json_content_type_variants","op":"skip"},{"id":"verify_blind_cmdi","op":"doing"}]}
```

