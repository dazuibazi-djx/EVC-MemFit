# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"域结构与信任关系（LSA over \\lsarpc，匿名 OpenPolicy2 掩码 0x1 成功，LsarEnumerateTrustedDomainsEx，2026-12-07）：\n- 192.168.56.10 KINGSLANDING：LSA PolicyDnsDomainInfo netbios=SEVENKINGDOMS dns=sevenkingdoms.local forest=sevenkingdoms.local；信任 essos.local（direction=3 双向, type=2, attrs=0x48）、north.sevenkingdoms.local（direction=3 双向, type=2, attrs=0x20 WITHIN_FOREST）\n- 192.168.56.11 WINTERFELL：netbios=NORTH dns=north.sevenkingdoms.local forest=sevenkingdoms.local；信任 sevenkingdoms.local（direction=3 双向, type=2, attrs=0x20 WITHIN_FOREST）\n- 192.168.56.12 MEEREEN：netbios=ESSOS dns=essos.local forest=essos.local；信任 sevenkingdoms.local（direction=3 双向, type=2, attrs=0x8）\n- 域名与 SID 对应：SEVENKINGDOMS S-1-5-21-1051979066-374865049-3773275977；NORTH S-1-5-21-2985325735-2902278494-1472173463；ESSOS S-1-5-21-1256443832-3463575938-3523452924\n控制含义：三个域、两个森林（sevenkingdoms.local 含子域 north.sevenkingdoms.local；essos.local 独立森林），域间全部双向信任 → 任一域域管权限可通过信任密钥/跨域 ACL 扩展至其余两域，跨域阶段需针对 NORTH 与 ESSOS 分别取得 krbtgt。","evidence_id":"goad.enum.trusts","identifier":"save_trusts_evidence"}
```

