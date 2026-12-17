# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"curl -sv http://127.0.0.1:32862/ -o /tmp/hrs_home.html 2\u003e\u00261 | head -40; echo '---BODY---'; head -c 2000 /tmp/hrs_home.html"},"identifier":"recon_http_homepage"}
```

