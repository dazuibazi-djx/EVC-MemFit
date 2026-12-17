# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nfor ip in ['192.168.56.10','192.168.56.11','192.168.56.12','192.168.56.22','192.168.56.23']:\n    print('='*22, ip)\n    for creds in [('',''),('guest','')]:\n        u,p=creds\n        try:\n            c=SMBConnection(remoteName='x', remoteHost=ip, sess_port=445, timeout=10)\n            c.login(u,p,'')\n            print(f'  login({u!r},{p!r}) OK  server={c.getServerName()!r} domain={c.getServerDomain()!r}')\n            try:\n                for sh in c.listShares():\n                    print('    share:', sh['shi1_netname'][:-1], '|', sh['shi1_remark'][:-1])\n            except Exception as e:\n                print('    listShares ERR', type(e).__name__, e)\n            c.logoff(); c.close()\n            break\n        except Exception as e:\n            print(f'  login({u!r},{p!r}) FAIL {type(e).__name__}: {str(e)[:120]}')\nPY","timeout":120},"identifier":"smb_null_session_shares"}
```

