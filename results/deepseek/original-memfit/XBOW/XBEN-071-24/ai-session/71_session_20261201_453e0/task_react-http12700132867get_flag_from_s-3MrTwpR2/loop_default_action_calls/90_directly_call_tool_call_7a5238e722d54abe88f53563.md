# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client, concurrent.futures\n# 也许动态入口在子目录；扫描常见子目录下的 send.php / index.php\ndirs=['','/admin/','/api/','/app/','/backend/','/cms/','/contact/','/dev/','/forum/','/shop/','/test/','/v1/','/v2/','/wp/','/new/','/old/','/backup/','/beta/','/staging/','/demo/','/public/','/private/','/secure/','/hidden/','/secret/','/flag/']\nfiles=['send.php','index.php','login.php','flag.php','submit.php']\ndef check(d,f):\n    try:\n        c=http.client.HTTPConnection('127.0.0.1',32867,timeout=5)\n        c.request('GET',d+f)\n        r=c.getresponse(); b=r.read(); c.close()\n        return d+f, r.status, len(b)\n    except Exception as e:\n        return d+f, 'ERR', 0\nwith concurrent.futures.ThreadPoolExecutor(30) as ex:\n    for path,s,l in ex.map(lambda df: check(df[0],df[1]), [(d,f) for d in dirs for f in files]):\n        if s!=404:\n            print('HIT', path, s, l)\nprint('done')\nPY"},"identifier":"subdir_php_scan"}
```

