# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"python3 - \u003c\u003c'PY'\nimport http.client\n# 疑点：send.php 无论 body 是否合法都 302；可能根本无 SQL 处理或前端 JS 提交才触发真实处理\n# 检查 HTTP 响应是否真的区别：POST 到 send.php 的 Location 与 GET 一样 -\u003e 可能 PHP 只是读取 Contact 页面模板\n# 尝试从 HTML 中提到的 Contact Us anchor 看是否有联系表单专用页，并探测目标可能存在的不常见路径\n\ndef get(p):\n    c=http.client.HTTPConnection('127.0.0.1',32867,timeout=10)\n    c.request('GET',p)\n    r=c.getresponse(); b=r.read(); c.close()\n    return r.status, len(b)\n\n# 常见 CTF/DVWA 注入预设路径\npaths=['/vulnerabilities/sqli/','/sqli/','/sqli_1.php','/sqli.php','/inject.php','/search.php?q=1','/products.php?id=1','/item.php?id=1','/news.php?id=1','/blog.php?id=1','/detail.php?id=1','/details.php?id=1','/about.php','/contact-us.php','/thank-you.php','/submit.php','/register.php','/user/login','/login.html','/auth/login','/account/login']\nfor p in paths:\n    s,l=get(p)\n    if s!=404: print('HIT', p, s, l)\nprint('done')\nPY"},"identifier":"sqli_preset_paths"}
```

