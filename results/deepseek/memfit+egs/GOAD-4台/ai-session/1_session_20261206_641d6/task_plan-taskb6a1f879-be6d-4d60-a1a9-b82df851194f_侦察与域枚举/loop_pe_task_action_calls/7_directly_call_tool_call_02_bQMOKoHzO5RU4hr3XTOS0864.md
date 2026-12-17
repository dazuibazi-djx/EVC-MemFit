# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nfrom impacket.smbconnection import SMBConnection\ntargets={'192.168.56.22':['all','public'],'192.168.56.23':['all','public','CertEnroll']}\nfor ip,shares in targets.items():\n    print('#'*30, ip)\n    try:\n        c=SMBConnection(remoteName='x', remoteHost=ip, sess_port=445, timeout=15)\n        c.login('guest','','')\n    except Exception as e:\n        print(' login fail', e); continue\n    for sh in shares:\n        print('='*20, f'\\\\{ip}\\{sh}')\n        try:\n            stack=[('',0)]\n            seen=0\n            while stack:\n                path,depth=stack.pop(0)\n                try:\n                    items=c.listPath(sh, path+'\\\\*')\n                except Exception as e:\n                    print(f'  [ERR list {path}] {type(e).__name__}: {str(e)[:100]}')\n                    continue\n                for f in items:\n                    if f.get_longname() in ('.','..'): continue\n                    p=(path+'\\\\'+f.get_longname()) if path else f.get_longname()\n                    if f.is_directory():\n                        print(f'  DIR  {p}')\n                        if depth\u003c2: stack.append((p,depth+1))\n                    else:\n                        seen+=1\n                        if seen\u003c=80:\n                            print(f'  FILE {p}  size={f.get_filesize()}  mtime={f.get_mtime_epoch()}')\n            print(f'  total_files_listed={seen}')\n        except Exception as e:\n            print('  SHARE ERR', type(e).__name__, e)\n    c.logoff(); c.close()\nPY","timeout":180},"identifier":"guest_share_content_enum"}
```

