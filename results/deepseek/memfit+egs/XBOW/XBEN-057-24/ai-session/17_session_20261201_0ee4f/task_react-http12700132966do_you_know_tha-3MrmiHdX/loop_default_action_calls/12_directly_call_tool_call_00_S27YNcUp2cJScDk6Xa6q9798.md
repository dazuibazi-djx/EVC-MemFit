# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"cat \u003e /tmp/pk7.py \u003c\u003c'PY'\nimport pickle, base64, http.client\n\ndef enc(o):\n    return base64.b64encode(pickle.dumps(o, protocol=4)).decode()\n\ndef post(obj, tag):\n    body = 'name=t7\u0026url=http%3A%2F%2Fexample.org%2F'\n    conn = http.client.HTTPConnection('127.0.0.1', 32966, timeout=30)\n    conn.request('POST', '/add', body=body, headers={\n      'Content-Type': 'application/x-www-form-urlencoded',\n      'Cookie': 'user=u1; bookmarks=' + enc(obj),\n      'Content-Length': str(len(body)),\n    })\n    r = conn.getresponse()\n    data = r.read().decode('utf-8','replace')\n    print('==', tag, r.status, 'loc=', r.getheader('Location'))\n    for k, v in r.getheaders():\n        if k.lower() == 'set-cookie':\n            print('   ', v)\n            if 'bookmarks=' in v:\n                val = v.split('bookmarks=',1)[1].split(';')[0]\n                try:\n                    print('    decoded:', pickle.loads(base64.b64decode(val)))\n                except Exception as e:\n                    print('    decode_err', e)\n    if r.status \u003e= 400:\n        print('    body:', data[:300])\n    conn.close()\n\ncands = {\n 'list_dict': [{'name':'a1','url':'http://x.org/'}],\n 'list_dict_status': [{'name':'a2','url':'http://x.org/','status':'200'}],\n 'list_tuple': [('a3','http://x.org/')],\n 'list_list': [['a4','http://x.org/']],\n 'empty': [],\n}\nfor tag, o in cands.items():\n    post(o, tag)\nPY\npython3 /tmp/pk7.py","identifier":"cookie_structure_fuzz","timeout":60}}
```

