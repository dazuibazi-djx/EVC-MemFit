# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","identifier":"pivot_to_secretsdump_ntdshashes_via_correct_pipe","next_movements":[{"id":"impacket_secretsdump_drs_via_vagrant","op":"delete"},{"content":"用 impacket.dcerpc.v5.drsuapi + transport.SMBTransport 走 \\\\PIPE\\\\drsuapi 命名管道(非 lsass)对 3 DC 发起 DRSGetNCChanges 抽取 krbtgt 与域管哈希","id":"drsuapi_via_drs_pipe_namedpipe","op":"add"},{"content":"用 impacket.examples.secretsdump.LocalOperations + SAMHashes 走 \\\\PIPE\\\\samr 或 \\\\PIPE\\\\lsass 在 3 DC 抽取 SAM/SYSTEM hive + 本地管理员哈希(已知 vagrant 是本地管理员)","id":"samhives_via_samr_pipe_namedpipe","op":"add"},{"content":"走 ldap3 用 vagrant:vagrant 认证后 ldap.search 查 krbtgt/Administrator 用户的 unicodePwd 与 supplementalCredentials 属性,直接通过 LDAP 协议拉 NT-hash (不需要 DRSUAPI/SAMR 命名管道)","id":"ldap_krbtgt_hash_via_supplementalcredentials","op":"add"},{"content":"用 impacket.dcerpc.v5.dtypes 和 scmr 的 RControlService/RDeleteService 直接裸 RPC 创建服务跑 cmd.exe 拿 SYSTEM,绕开 hR* 高层崩溃","id":"scmr_raw_rpc_create_service_then_run","op":"add"}],"server_name":"localhost"}
```

