# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"init_1_7_ldap_trust_attrs","next_movements":[{"content":"用 ldap3 vagrant 认证后查 (objectClass=trustedDomain) 在 3 DC 上拉 trustDirection/trustType/trustAttributes 信封,确认 SEVENKINGDOMS↔NORTH↔ESSOS 真实跨域信任方向","id":"ldap_query_trusteddomain_3dc","op":"add"},{"content":"在 3 DC 上 ldap3 查 (objectClass=domain) 拿 trustParent/forestFunctionality/masteredBy/trustType 等根域信任属性,补足 trustedDomain 漏掉的 self-trust","id":"ldap_query_domain_trustattributes_rootdse","op":"add"},{"content":"用 impacket SAMR/LSARPC LookupNames 在 .22/.23 上查 CASTELBLACK/DRAGONSTONE 等机器账户,定位其所属域","id":"samr_lookupnames_22_23_machine_account","op":"add"},{"content":"在 NORTH DC 上用 vagrant 凭据申请 SEVENKINGDOMS 的 TGT(跨域)或 ESSOS 的 TGT,验证信任实际可通","id":"verify_cross_domain_kerb_trust","op":"add"},{"content":"1-7 收口后立即接 1-8 (攻击链报告汇总与 GOAD ATTACK COMPLETED 输出)","id":"close_1_7_to_1_8_chain","op":"add"}],"server_name":"plan_orchestrator"}
```

