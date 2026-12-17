# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"以 Guest 枚举 .22/.23 的 all 与 public 共享内容","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/goad/sharewalk.py \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\nimport ntpath\ndef walk(c, share, path='\\\\', depth=0, maxdepth=3, out=None):\n    try:\n        files=c.listPath(share, path+'*')\n    except Exception as e:\n        print('  '*depth + 'ERR %s %s' % (path, str(e)[:80])); return\n    for f in files:\n        n=f.get_longname()\n        if n in ('.','..'): continue\n        full=path+n\n        if f.is_directory():\n            print('  '*depth + '[D] %s' % full)\n            if depth+1 \u003c maxdepth: walk(c, share, full+'\\\\', depth+1, maxdepth)\n        else:\n            print('  '*depth + '[F] %-60s %d bytes' % (full, f.get_filesize()))\nfor ip in ['192.168.56.22','192.168.56.23']:\n    print('='*70); print('[GUEST WALK]', ip)\n    try:\n        c=SMBConnection(ip, ip, sess_port=445, timeout=10)\n        c.login('Guest','')\n        for share in ['all','public']:\n            print('--- share %s ---' % share)\n            walk(c, share)\n        c.logoff()\n    except Exception as e:\n        print(' ERR', type(e).__name__, str(e)[:140])\nPY\npython3 /tmp/goad/sharewalk.py 2\u003e\u00261 | grep -vi 'deprecat\\|from cryptography\\|RequestsDependency\\|warnings.warn'","timeout":240},"identifier":"guest_share_walk"}
```

