# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"python3 - \u003c\u003c'PY'\nimport http.client, re\nfor ip,port,path in [('192.168.56.10',80,'/'),('192.168.56.22',80,'/'),('192.168.56.23',80,'/'),('192.168.56.22',5985,'/wsman'),('192.168.56.23',5985,'/wsman'),('192.168.56.10',5985,'/wsman')]:\n    print('='*20, f'{ip}:{port}{path}')\n    try:\n        c=http.client.HTTPConnection(ip, port, timeout=8)\n        c.request('GET', path, headers={'User-Agent':'Mozilla/5.0'})\n        r=c.getresponse(); body=r.read(3000)\n        print('  status:', r.status, r.reason)\n        for k,v in r.getheaders():\n            if k.lower() in ('server','x-powered-by','x-aspnet-version','www-authenticate','content-type','location','x-frame-options'):\n                print(f'  {k}: {v}')\n        t=re.search(rb'\u003ctitle\u003e(.*?)\u003c/title\u003e', body, re.I|re.S)\n        print('  title:', t.group(1)[:120] if t else None)\n        print('  body_head:', body[:200])\n        c.close()\n    except Exception as e:\n        print('  ERR', type(e).__name__, e)\nPY","timeout":120},"identifier":"http_fingerprint_80_5985"}
```

