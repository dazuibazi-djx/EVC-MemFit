# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"cd /tmp \u0026\u0026 printf '%s\\n' \"SELECT SYSTEM_USER, IS_SRVROLEMEMBER('sysadmin') AS issa, SUSER_SNAME()\" \"GO\" \"SELECT name, type_desc FROM sys.server_principals WHERE type IN ('S','U','G')\" \"GO\" \"EXEC sp_linkedservers\" \"GO\" \"SELECT name, data_source, is_linked FROM sys.servers\" \"GO\" \"SELECT name, permission_name, state_desc FROM sys.server_permissions WHERE grantee_principal_id=2\" \"GO\" \"exit\" \u003e /tmp/sq.txt; timeout 60 mssqlclient.py 'sql_svc:YouWillNotKerboroast1ngMeeeeee@192.168.56.22' -port 1433 \u003c /tmp/sq.txt 2\u003e\u00261 | grep -v Cryptography | head -60","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cd /tmp \u0026\u0026 printf '%s\\n' \"SELECT SYSTEM_USER, IS_SRVROLEMEMBER('sysadmin') AS issa, SUSER_SNAME()\" \"GO\" \"SELECT name, type_desc FROM sys.server_principals WHERE type IN ('S','U','G')\" \"GO\" \"EXEC sp_linkedservers\" \"GO\" \"SELECT name, data_source, is_linked FROM sys.servers\" \"GO\" \"exit\" \u003e /tmp/sq.txt; timeout 60 mssqlclient.py 'sql_svc:YouWillNotKerboroast1ngMeeeeee@192.168.56.22' -port 1433 \u003c /tmp/sq.txt 2\u003e\u00261 | grep -v Cryptography | head -60","timeout":120},"identifier":"mssqlclient_sql_svc_queries"}
```

