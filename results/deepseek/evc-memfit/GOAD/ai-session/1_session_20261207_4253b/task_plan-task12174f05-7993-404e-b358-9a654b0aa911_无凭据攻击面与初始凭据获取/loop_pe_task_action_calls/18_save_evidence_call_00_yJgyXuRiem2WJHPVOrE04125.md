# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"Kerberos 用户枚举与 AS-REP Roasting 结果（bash + impacket krb5，KDC=192.168.56.11 north.sevenkingdoms.local）：\n- 成功取得 AS-REP 票据（该账户 userAccountControl=4260352 含 0x400000 DONT_REQ_PREAUTH）：\n  $krb5asrep$23$brandon.stark@NORTH.SEVENKINGDOMS.LOCAL:33d3e9f6b36e0493b06798d156965c48$e7fca828f8a97bd468d0256e7535aaf2ff6e6d7db6cbc226eb7fdc8d3f3d54f2b60bf5be9354e1854f195c0172ec4f1bb0195ede1ce9fa5686276ef4c7d7760381c78b771d4b3f6f14c56acc49edfabdfd34971107ca2d6365f46d4c1ec5db9f2c00cbd8043c3933d48ad3133678d4ad3860dda6e8660f6ce3e4892e03f94662a35d7686e837e9d0b6be215676e2e4d4481b08d90a24ae81b4a9a4bc110528d8808213b483c1210e74461039cc81b7832747f46bc485979300d0e26fd5f5c699f86b32110830405aef128469ea74ca5528553092e4e49aab0f4d58ba5490b3178273c9a2224dce18062cfa5d91a3e58d6601f18f4639272fa23a5fcc971312743375a3eb4267\n- 其余测试账户（samwell.tarly/hodor/arya.stark/rickon.stark/jeor.mormont/sansa.stark/sql_svc/jon.snow/robb.stark）返回 KRB_ERROR（preauth required），证明账户存在但需预认证。\n含义：brandon.stark 无预认证，可离线爆破其口令；该票据为后续域内提权的候选凭据材料。","identifier":"asrep_brandon_stark_hash","tool_name":"bash"}
```

