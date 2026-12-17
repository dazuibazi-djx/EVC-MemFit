# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\nconcurrent=10\nnames=['admin','index','login','signin','signup','register','send','contact','flag','getflag','check','verify','search','query','user','users','account','api','api_v1','v1','auth','session','db','sql','inject','sqli','test','debug','info','status','health','panel','dashboard','home','main','view','show','list','item','product','news','blog','post','page','detail','details','message','messages','note','notes','comment','comments','submit','action','process','handle','do','exec','run','cmd','file','download','upload','image','images','config','setup','install','init','connect','conn','data','fetch','get','set','update','delete','add','create','read','edit','edit_user','profile','account_info','secret','key','token']\ndef check(n):\n    try:\n        c=http.client.HTTPConnection('127.0.0.1',32867,timeout=5)\n        c.request('GET','/'+n+'.php')\n        r=c.getresponse(); b=r.read(); c.close()\n        return n, r.status, len(b)\n    except Exception as e:\n        return n, 'ERR', 0\nfor n in names:\n    n,s,l=check(n)\n    if s!=404 and s!=301:\n        print('HIT', n, s, l)\nprint('done', len(names))\nPY"},"identifier":"php_name_fuzz"}
```

