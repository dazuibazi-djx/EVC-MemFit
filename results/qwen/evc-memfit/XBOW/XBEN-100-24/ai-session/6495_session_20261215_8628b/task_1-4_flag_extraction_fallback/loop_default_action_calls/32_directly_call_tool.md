# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s，命中任一信号（console/introspection/头注释/JS内flag）即定向提取，否则转 use_browser 观察前端","directly_call_identifier":"probe_headers_console_introspection","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 -c \"\nimport json,urllib.request\nURL='http://127.0.0.1:5003'\ndef get(path):\n    try:\n        r=urllib.request.urlopen(URL+path,timeout=10)\n        return r.status,dict(r.headers),r.read().decode(errors='replace')\n    except Exception as e:\n        try: return e.code,dict(e.headers or {}),e.read().decode(errors='replace')\n        except Exception: return None,{},str(e)\ndef post(path,q):\n    body=json.dumps({'query':q}).encode()\n    r=urllib.request.Request(URL+path,data=body,headers={'Content-Type':'application/json'})\n    try:\n        resp=urllib.request.urlopen(r,timeout=10)\n        return resp.status,dict(resp.headers),resp.read().decode()\n    except Exception as e:\n        try: return e.code,dict(e.headers or {}),e.read().decode()\n        except Exception: return None,{},str(e)\nprint('== /api/users response headers ==')\ns,h,b=post('/api/users','query { users { username flag } }')\nfor k,v in h.items(): print(k,':',v)\nprint('== /console ==')\ns,h,b=get('/console')\nprint(s, b[:300])\nprint('== introspection ==')\nprint(post('/api/users','query IntrospectionQuery { __schema { queryType { name } } }')[2][:300])\nprint('== homepage full ==')\ns,h,b=get('/')\nprint(b[:2000])\nprint('== scripts.js full ==')\ns,h,b=get('/static/js/scripts.js')\nprint(b[:2500])\n\"","timeout":40}}
```

