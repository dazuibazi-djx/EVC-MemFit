# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"读取完整 NTDS 哈希文件与 LSA 明文口令","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad/loot \u0026\u0026 echo '=== .ntds ==='; cat dc02_local.txt.ntds; echo; echo '=== .secrets (tail) ==='; grep -aE 'DefaultPassword|\\$MACHINE|plain_password' dc02_local.txt.secrets | head -10; echo '=== .kerberos ==='; head -20 dc02_local.txt.ntds.kerberos","timeout":60},"identifier":"cat_ntds_and_secrets"}
```

