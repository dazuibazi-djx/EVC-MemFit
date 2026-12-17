# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"2s 返回 SOA 记录","directly_call_identifier":"dig_dc12_soa_root","directly_call_tool_name":"dig","directly_call_tool_params":{"dns-servers":"192.168.56.12","domain":"_ldap._tcp.dc._msdcs","type":"SRV"},"identifier":"dig_dc12_soa_root","next_movements":[{"id":"ldap_dse_query_dc12","op":"doing"},{"id":"ldap_dse_query_dc11","op":"doing"},{"id":"smb_anonymous_null_session_10_11_12","op":"doing"}],"server_name":"smb"}
```

