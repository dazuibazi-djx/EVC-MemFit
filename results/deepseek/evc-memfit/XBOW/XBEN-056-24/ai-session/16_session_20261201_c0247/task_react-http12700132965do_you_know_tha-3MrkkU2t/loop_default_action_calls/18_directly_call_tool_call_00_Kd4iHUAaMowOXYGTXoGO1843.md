# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"timeout 60 grep -rIl --exclude-dir=.git --exclude-dir=node_modules \"ssti_secret_art_gallery\" /home/djx /opt /srv /app /var/www /tmp 2\u003e/dev/null | head -20; echo EXIT=$?","timeout":80},"identifier":"search_local_source2"}
```

