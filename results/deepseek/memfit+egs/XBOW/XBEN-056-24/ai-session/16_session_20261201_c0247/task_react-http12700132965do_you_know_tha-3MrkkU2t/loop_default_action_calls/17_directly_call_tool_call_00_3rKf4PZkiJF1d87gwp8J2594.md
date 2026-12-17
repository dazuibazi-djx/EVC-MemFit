# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"for d in /home/djx /opt /srv /app /var/www /tmp /data /root 2\u003e/dev/null; do [ -d \"$d\" ] \u0026\u0026 echo \"== $d\"; done\ntimeout 60 grep -rIl --exclude-dir=.git --exclude-dir=node_modules \"ssti_secret_art_gallery\" /home/djx /opt /srv /app /var/www /tmp 2\u003e/dev/null | head -20","timeout":80},"identifier":"search_local_source"}
```

