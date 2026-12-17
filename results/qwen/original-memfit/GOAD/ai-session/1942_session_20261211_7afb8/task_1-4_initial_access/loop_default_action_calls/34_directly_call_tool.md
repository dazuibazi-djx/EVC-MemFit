# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 第10/42条 .22 jon.snow 锁定信号上报","directly_call_identifier":"report_weak_pw_22_jon_snow_lockout_10_42","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"parameter":"password","payload":"jon.snow:Password123 / jon.snow:Welcome1 / jon.snow:Passw0rd / jon.snow:Winter2019 / jon.snow:Targaryen2019 / jon.snow:vagrant","severity":"high","summary":"域成员主机 CASTELBLACK (192.168.56.22) 的 SMB 445 服务针对账户 jon.snow 触发 STATUS_ACCOUNT_LOCKED_OUT 0xc0000234 — 证明 jon.snow 账户存在且在 .22 上属于已接入域（受 AD 账户锁定策略统一管控），但已被攻击者的多次错误口令尝试锁定。该信号是关键反常证据：jon.snow 在 .22 上已被锁但在其他主机上仍可尝试，AD 锁定策略典型 3-5 次失败锁定。需在 .23 主机或重新计时后再喷洒 jon.snow 凭据。","target":"192.168.56.22:445","title":"SMB 账户锁定信号 / SMB account lockout observed on CASTELBLACK (192.168.56.22) account jon.snow","type":"weak-pass"},"next_movements":[{"id":"bulk_risk_via_bash_loop","op":"doing"},{"id":"wrap_1_4_summary_and_close","op":"doing"},{"id":"kerberos_tgt_request_dcsync_spn","op":"doing"},{"id":"winrm_5985_http_basic_probe","op":"doing"},{"id":"smb_session_key_export","op":"doing"},{"id":"resolve_smb_access_denied_contradiction","op":"doing"},{"id":"log_valid_credential_first_hit","op":"doing"},{"id":"smb_password_spray_5hosts","op":"doing"}]}
```

