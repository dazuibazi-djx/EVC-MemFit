# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 SMB1 方言尝试匿名共享枚举","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/goad/shares4.py \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nfor ip in ['192.168.56.12','192.168.56.23','192.168.56.10','192.168.56.11','192.168.56.22']:\n    print('='*66); print('[SMB1 SHARES]', ip)\n    try:\n        c=SMBConnection(ip, ip, sess_port=445, timeout=10, preferredDialect='NT LM 0.12')\n        print(' dialect:', c.getDialect())\n        c.login('', '')\n        print(' anonymous login: OK')\n        for s in c.listShares():\n            print('   share: %-18s type=%s remark=%s' % (s['shi1_netname'].rstrip('\\x00'), s['shi1_type'], s['shi1_remark'].rstrip('\\x00')))\n        c.logoff()\n    except Exception as e:\n        print(' ERR: %s %s' % (type(e).__name__, str(e)[:140]))\nPY\npython3 /tmp/goad/shares4.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'","timeout":240},"identifier":"smb1_share_enum"}
```

