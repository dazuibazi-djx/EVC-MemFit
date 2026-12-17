# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport socket, concurrent.futures as cf\nports=[53,80,88,135,139,389,443,445,464,636,1433,3268,3269,3389,5985,8080]\ndef chk(args):\n    ip,p=args\n    s=socket.socket(); s.settimeout(0.7)\n    try:\n        return (ip,p,s.connect_ex((ip,p))==0)\n    except Exception:\n        return (ip,p,False)\n    finally:\n        s.close()\ntasks=[(f'192.168.56.{i}',p) for i in range(1,255) for p in ports]\nres={}\nwith cf.ThreadPoolExecutor(max_workers=400) as ex:\n    for ip,p,ok in ex.map(chk,tasks):\n        if ok: res.setdefault(ip,[]).append(p)\nprint('=== OPEN (tcp connect) ===')\nfor ip in sorted(res, key=lambda x:int(x.split('.')[-1])):\n    print(ip, sorted(res[ip]))\nprint('=== HOSTS:', len(res), '===')\nPY","timeout":180},"identifier":"subnet_tcp_sweep"}
```

