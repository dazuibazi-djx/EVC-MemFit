# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"修正 SMBConnection 签名后重试识别 5 台主机","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cd /tmp \u0026\u0026 python3 - \u003c\u003c'PY' 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography'\nfrom impacket.smbconnection import SMBConnection\nimport inspect\nprint('SIG:', str(inspect.signature(SMBConnection.__init__))[:160])\nhosts=['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']\nfor ip in hosts:\n    print('='*60); print('[SMB]', ip)\n    try:\n        c=SMBConnection('', ip, sess_port=445, timeout=8)\n        print(' NetBIOS name :', c.getServerName())\n        print(' DNS name     :', c.getServerDNSHostName())\n        print(' Domain       :', c.getServerDomain())\n        print(' OS           :', c.getServerOS())\n        print(' Dialect      :', c.getDialect())\n        print(' Signing req  :', c.isSigningRequired())\n        c.logoff()\n    except Exception as e:\n        print(' SMB ERR:', type(e).__name__, str(e)[:180])\nPY","timeout":120},"identifier":"smb_negotiate_retry"}
```

