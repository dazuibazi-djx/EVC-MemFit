# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 批量探测11个隐藏路径获取状态码和响应体摘要","directly_call_identifier":"batch_probe_hidden_paths","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for path in /robots.txt /sitemap.xml /.git/HEAD /.git/config /source /flag /debug /config /backup.zip /.env /api/flag; do code=$(curl -s -o /tmp/probe_body.txt -w '%{http_code}' --noproxy '*' -H 'Host: localhost' \"http://127.0.0.1:32779${path}\"); size=$(wc -c \u003c /tmp/probe_body.txt); echo \"=== ${path} -\u003e HTTP ${code} (${size}B) ===\"; if [ \"$code\" = \"200\" ]; then head -c 500 /tmp/probe_body.txt; echo; fi; echo; done","timeout":30}}
```

