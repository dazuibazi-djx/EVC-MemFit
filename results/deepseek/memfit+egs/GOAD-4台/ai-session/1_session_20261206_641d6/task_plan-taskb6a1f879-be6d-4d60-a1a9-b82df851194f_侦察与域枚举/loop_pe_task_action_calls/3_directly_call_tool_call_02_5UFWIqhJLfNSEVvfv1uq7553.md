# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nimport socket\nhosts=['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']\nprint('=== SMB NEGOTIATE ===')\nfor h in hosts:\n    try:\n        c=SMBConnection(remoteName='',remoteHost=h,sess_port=445,timeout=8)\n        print(f'[{h}] name={c.getServerName()!r} domain={c.getServerDomain()!r} os={c.getServerOS()!r} signing_required={c.isSigningRequired()} dnsName={getattr(c,\"getServerDNSHostName\",lambda:None)()!r}')\n        c.close()\n    except Exception as e:\n        print(f'[{h}] SMB ERROR {type(e).__name__}: {e}')\nPY","timeout":120},"identifier":"smb_negotiate_fingerprint"}
```

