# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"匿名登录枚举 5 台主机 SMB 共享","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"mkdir -p /tmp/goad \u0026\u0026 cat \u003e /tmp/goad/shares.py \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection, SessionError\nhosts=['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']\nfor ip in hosts:\n    print('='*64)\n    print('[SHARES]', ip)\n    try:\n        c=SMBConnection(ip, ip, sess_port=445, timeout=10)\n        c.login('', '')\n        print(' login: anonymous OK')\n        shares=c.listShares()\n        for s in shares:\n            name=s['shi1_netname'][:-1] if s['shi1_netname'].endswith('\\x00') else s['shi1_netname']\n            print('   share: %-18s type=%s remark=%s' % (name, s['shi1_type'], s['shi1_remark']))\n        c.logoff()\n    except SessionError as e:\n        print(' SMB SessionError:', e.getErrorCode(), e.getErrorString())\n    except Exception as e:\n        print(' ERR:', type(e).__name__, str(e)[:200])\nPY\npython3 /tmp/goad/shares.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography'","timeout":180},"identifier":"smb_share_enum"}
```

