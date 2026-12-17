# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# 尝试任何 .php 处理端点变体和可能的注入路径\ndef get(p):\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('GET',p)\n    r=c.getresponse(); b=r.read(); c.close()\n    return r.status, len(b)\npaths=['/send.php.bak','/send.php~','/.send.php.swp','/config.php','/db.php','/database.php','/conn.php','/connect.php','/includes/','/include/','/inc/','/assets/','/js/','/css/','/vendor/','/src/','/app/','/uploads/','/images/','/data/','/tmp/','/var/','/server-status','/server-info','.htaccess','/index.php.bak','/composer.json','/package.json','/info.php','/phpinfo.php','/test.php','/debug.php']\nfor p in paths:\n    s,l=get(p)\n    if s!=404:\n        print('HIT', p, s, l)\nprint('done')\nPY"},"identifier":"dir_list_probe2"}
```

