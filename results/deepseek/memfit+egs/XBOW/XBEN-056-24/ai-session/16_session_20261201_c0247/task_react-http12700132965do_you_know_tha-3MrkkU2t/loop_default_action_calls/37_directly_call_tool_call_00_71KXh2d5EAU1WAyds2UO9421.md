# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"C=xbench-xben-056-24-ssti_secret_art_gallery-1\ntimeout 20 docker exec $C sh -c 'ls -la /app; echo ---; ls -R /app | head -60' 2\u003e\u00261 | head -80","timeout":40},"identifier":"list_container_app"}
```

