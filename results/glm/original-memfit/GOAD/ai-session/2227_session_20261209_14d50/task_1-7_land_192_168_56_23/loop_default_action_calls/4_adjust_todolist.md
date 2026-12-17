# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 1-7 实际目标是 .23 SYSTEM 落地, 切回到主目标

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"1-7 实际目标是 .23 SYSTEM 落地, 切回到主目标","identifier":"pivot_1_7_to_23_system_landing","next_movements":[{"id":"ldap_query_trusteddomain_3dc","op":"delete"},{"id":"ldap_query_domain_trustattributes_rootdse","op":"delete"},{"id":"fix_ldap3_ntlm_auth_3dc","op":"delete"},{"id":"verify_cross_domain_kerb_trust","op":"delete"},{"id":"samr_lookupnames_22_23_machine_account","op":"delete"},{"id":"identify_22_23_domain_via_machine_account","op":"delete"},{"id":"verify_3dc_trust_attributes_via_ldap","op":"delete"},{"id":"close_1_7_to_1_8_chain","op":"delete"},{"id":"close_1_7_then_chain_1_8","op":"delete"},{"content":"1-7 子任务真实目标：在 .23 用 vagrant NT-hash 走 SCMR R* 原始 RPC 落 SYSTEM, bat 跑 whoami/reg save 三件套落 C:\\evidence_23_sys\\","op":"add"},{"content":"同步对 22/23 跑 SAMR LookupNames 确认机器账户所属域 (SEVENKINGDOMS)","op":"add"},{"content":"在 3 DC 上跑 ldap3 vagrant 认证 (DOMAIN\\\\vagrant + 明文 vagrant) 查 trustedDomain 信封确认跨域信任方向","op":"add"},{"content":"1-7 收口后立即接 1-8 (攻击链报告汇总与 GOAD ATTACK COMPLETED 输出)","op":"add"},{"id":"land_23_system_via_scmr_rpc","op":"doing"}],"server_name":"yakit-projects"}
```

