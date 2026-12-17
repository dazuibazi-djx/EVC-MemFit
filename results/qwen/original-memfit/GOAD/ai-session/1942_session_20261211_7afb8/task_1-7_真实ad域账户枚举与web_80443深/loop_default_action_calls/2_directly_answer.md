# Action Call Record

## Action

- Name: directly_answer
- Human Readable Thought: 

## Params

```json
{"@action":"directly_answer","answer_payload":"1-7 启动: 走 impacket-GetNPUsers + GetUserSPNs 拿真实 AD 域账户, 同步对 .22:80 /upload 做 WebDAV/SCF 强制认证。\n\n第一步先验证 impacket-GetNPUsers 在本环境是否可用 (子包可能未装, 需 python3 -m 或走 impacket.examples.GetNPUsers 直接调用), 然后对 3 个 AD 域各做一次探测。","identifier":"1_7_credential_discovery_v1","next_movements":[{"id":"1_7_impacket_credential_discovery","op":"doing"},{"id":"1_7_run_getnpusers_3domains","op":"add"},{"id":"1_7_run_getuserspns_3domains","op":"add"},{"id":"1_7_webdav_scf_ntlmv2_relay","op":"add"},{"id":"1_7_consolidate_neg_evidence","op":"add"}]}
```

